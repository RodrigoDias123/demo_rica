# Testing with Floci

[Floci](https://github.com/floci-io/floci) is a local AWS emulator. Here it runs inside the minikube cluster (release `demorica-floci`, namespace `floci`) and serves every service on port **4566**. It accepts any credentials and costs nothing.

This guide assumes the infra is already up (see the [main README](../README.md), steps 1 to 6).

| From | Endpoint |
|------|----------|
| Your devcontainer terminal (with port-forward) | `http://localhost:4566` |
| A pod inside the cluster | `http://demorica-floci.floci.svc.cluster.local:4566` |

Account: `000000000000` · Region: `us-east-1` · Credentials: `test` / `test`

## 1. Setup

### Port-forward

Open a separate terminal and leave it open:

```bash
kubectl -n floci port-forward svc/demorica-floci 4566:4566
```

Check that Floci answers:

```bash
curl -s http://localhost:4566/_floci/health
```

### AWS CLI

The devcontainer doesn't include the AWS CLI. To install it:

```bash
curl -fsSL "https://awscli.amazonaws.com/awscli-exe-linux-$(uname -m).zip" -o /tmp/awscliv2.zip
unzip -q /tmp/awscliv2.zip -d /tmp && sudo /tmp/aws/install && rm -rf /tmp/aws /tmp/awscliv2.zip
```

### Environment variables

```bash
export AWS_ACCESS_KEY_ID=test
export AWS_SECRET_ACCESS_KEY=test
export AWS_DEFAULT_REGION=us-east-1
export AWS_ENDPOINT_URL=http://localhost:4566

aws sts get-caller-identity      # "Account": "000000000000"
```

With `AWS_ENDPOINT_URL` set, the AWS CLI (v2) and recent SDKs use Floci without `--endpoint-url`.

## 2. Chart smoke test

The Floci chart ships a test that creates and deletes an S3 bucket and an SQS queue:

```bash
helm test demorica-floci -n floci --logs
```

If it ends with `Succeeded`, Floci is working inside the cluster.

## 3. Tests per service

### S3

```bash
aws s3 mb s3://test
echo "hello floci" > /tmp/hello.txt
aws s3 cp /tmp/hello.txt s3://test/hello.txt
aws s3 ls s3://test
aws s3 cp s3://test/hello.txt -          # prints "hello floci"
aws s3 rb s3://test --force              # deletes the bucket and its contents
```

The `app/vote/ops` remote state is in S3 too:

```bash
aws s3 ls s3://terraform-remote-state --recursive
# env:/dev/vote-app/terraform.tfstate
```

### SQS

```bash
aws sqs create-queue --queue-name votes
Q=http://localhost:4566/000000000000/votes
aws sqs send-message --queue-url $Q --message-body '{"vote":"a"}'
aws sqs receive-message --queue-url $Q
aws sqs delete-queue --queue-url $Q
```

> The `QueueUrl` Floci returns uses the cluster's internal address (`demorica-floci.floci.svc...`), which doesn't work outside the cluster. From your terminal, use `http://localhost:4566/000000000000/<queue>` as above.

### SNS → SQS

```bash
aws sqs create-queue --queue-name notifications
T=$(aws sns create-topic --name events --query TopicArn --output text)
aws sns subscribe --topic-arn $T --protocol sqs \
  --notification-endpoint arn:aws:sqs:us-east-1:000000000000:notifications
aws sns publish --topic-arn $T --message "new vote"
aws sqs receive-message --queue-url http://localhost:4566/000000000000/notifications
```

### DynamoDB

```bash
aws dynamodb create-table --table-name votes \
  --attribute-definitions AttributeName=voter_id,AttributeType=S \
  --key-schema AttributeName=voter_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST
aws dynamodb put-item --table-name votes --item '{"voter_id":{"S":"abc"},"vote":{"S":"a"}}'
aws dynamodb get-item --table-name votes --key '{"voter_id":{"S":"abc"}}'
aws dynamodb scan --table-name votes
aws dynamodb delete-table --table-name votes
```

### Secrets Manager and SSM Parameter Store

```bash
aws secretsmanager create-secret --name redis-password --secret-string 's3cr3t'
aws secretsmanager get-secret-value --secret-id redis-password --query SecretString --output text

aws ssm put-parameter --name /vote/option_a --value Cats --type String
aws ssm get-parameter --name /vote/option_a --query Parameter.Value --output text
```

### IAM

```bash
aws iam create-role --role-name lambda-role \
  --assume-role-policy-document '{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"lambda.amazonaws.com"},"Action":"sts:AssumeRole"}]}'
aws iam list-roles --query 'Roles[].RoleName'
```

### Lambda

Floci runs each Lambda as a **pod** in the `floci` namespace. On the first invocation minikube pulls the `public.ecr.aws/lambda/python:3.12` image, so it can take a few minutes and needs internet access.

```bash
mkdir -p /tmp/fn && cat > /tmp/fn/index.py <<'EOF'
def handler(event, context):
    return {"message": "hello " + event.get("name", "world")}
EOF
(cd /tmp/fn && python3 -c 'import zipfile; z=zipfile.ZipFile("function.zip","w"); z.write("index.py"); z.close()')

aws lambda create-function --function-name hello \
  --runtime python3.12 --handler index.handler --timeout 30 \
  --role arn:aws:iam::000000000000:role/lambda-role \
  --zip-file fileb:///tmp/fn/function.zip
aws lambda wait function-active-v2 --function-name hello

aws lambda invoke --function-name hello --cli-read-timeout 600 \
  --cli-binary-format raw-in-base64-out --payload '{"name":"rica"}' /tmp/out.json
cat /tmp/out.json                         # {"message": "hello rica"}

kubectl -n floci get pods                 # shows the Lambda pod
aws lambda delete-function --function-name hello
```

## 4. Testing from inside the cluster

This is how apps in the cluster use Floci, without a port-forward:

```bash
kubectl run awscli --rm -it --restart=Never --image=amazon/aws-cli \
  --env AWS_ACCESS_KEY_ID=test --env AWS_SECRET_ACCESS_KEY=test --env AWS_DEFAULT_REGION=us-east-1 \
  --env AWS_ENDPOINT_URL=http://demorica-floci.floci.svc.cluster.local:4566 \
  -- s3 ls
```

To use Floci from an app in the cluster, give it the same variables (`AWS_ENDPOINT_URL`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION`), for example in the chart's `configMap`.

## 5. Tests in code

### Python (boto3 + pytest)

```bash
pip install boto3 pytest
```

`test_floci.py`:

```python
import os
import uuid

import boto3
import pytest

ENDPOINT = os.getenv("AWS_ENDPOINT_URL", "http://localhost:4566")
KW = dict(
    endpoint_url=ENDPOINT,
    region_name="us-east-1",
    aws_access_key_id="test",
    aws_secret_access_key="test",
)


@pytest.fixture
def s3():
    return boto3.client("s3", **KW)


@pytest.fixture
def sqs():
    return boto3.client("sqs", **KW)


def test_s3_put_get(s3):
    bucket = f"test-{uuid.uuid4().hex[:8]}"
    s3.create_bucket(Bucket=bucket)
    s3.put_object(Bucket=bucket, Key="hello.txt", Body=b"hello floci")
    body = s3.get_object(Bucket=bucket, Key="hello.txt")["Body"].read()
    assert body == b"hello floci"
    s3.delete_object(Bucket=bucket, Key="hello.txt")
    s3.delete_bucket(Bucket=bucket)


def test_sqs_send_receive(sqs):
    name = f"test-{uuid.uuid4().hex[:8]}"
    sqs.create_queue(QueueName=name)
    url = f"{ENDPOINT}/000000000000/{name}"   # the returned QueueUrl uses the cluster's internal DNS
    sqs.send_message(QueueUrl=url, MessageBody='{"vote": "a"}')
    msgs = sqs.receive_message(QueueUrl=url, WaitTimeSeconds=2)["Messages"]
    assert msgs[0]["Body"] == '{"vote": "a"}'
    sqs.delete_queue(QueueUrl=url)
```

```bash
pytest -v test_floci.py
```

### Terraform

Use the same `provider "aws"` as [terraform.tf](terraform.tf): `test` credentials, the `skip_credentials_validation`, `skip_metadata_api_check` and `skip_requesting_account_id` options, `s3_use_path_style = true`, and an `endpoints` block with each service pointed at `http://localhost:4566`. A service missing from the `endpoints` block goes to real AWS, so add every new service you use there.

## 6. Seeing what's in Floci

```bash
kubectl -n floci logs deploy/demorica-floci -f       # every API request shows up in the log
aws s3 ls
aws sqs list-queues
aws dynamodb list-tables
aws lambda list-functions --query 'Functions[].FunctionName'
```

## Notes

- **Data lives in memory.** If the Floci pod restarts, everything is lost, including the `terraform-remote-state` bucket. To recreate it, run `terraform apply` in `infra/`.
- **`connection refused` on `localhost:4566`** means the port-forward dropped (this happens when the pod restarts). Open it again.
- **IAM policies are not checked.** By default Floci has `FLOCI_SERVICES_IAM_ENFORCEMENT_ENABLED=false`, so a test that passes here can fail on real AWS for lack of permissions. To test permissions, turn that option on in the chart's `floci.env`.
