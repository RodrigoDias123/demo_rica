import logging

import pytest
from pydantic import ValidationError

from vote.config import Settings, load_settings


def test_defaults(monkeypatch: pytest.MonkeyPatch) -> None:
    for name in ("OPTION_A", "OPTION_B", "APP_VERSION", "REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD"):
        monkeypatch.delenv(name, raising=False)

    settings = Settings()

    assert (settings.option_a, settings.option_b, settings.app_version) == ("Cats", "Dogs", "dev")
    assert (settings.redis_host, settings.redis_port, settings.redis_password) == ("redis", 6379, None)


def test_reads_environment_variables(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("OPTION_A", "Tabs")
    monkeypatch.setenv("REDIS_PORT", "6380")
    monkeypatch.setenv("REDIS_PASSWORD", "s3cret")
    monkeypatch.setenv("LOG_LEVEL", "WARN")

    settings = Settings()

    assert settings.option_a == "Tabs"
    assert settings.redis_port == 6380
    assert settings.redis_password is not None
    assert settings.redis_password.get_secret_value() == "s3cret"
    assert settings.log_level == "warn"
    assert settings.logging_level == logging.WARNING


def test_password_is_hidden_in_repr() -> None:
    assert "s3cret" not in repr(Settings(redis_password="s3cret"))


def test_empty_password_means_no_password(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("REDIS_PASSWORD", "")

    assert Settings().redis_password is None


@pytest.mark.parametrize("port", ["0", "70000", "redis"])
def test_rejects_invalid_ports(monkeypatch: pytest.MonkeyPatch, port: str) -> None:
    monkeypatch.setenv("REDIS_PORT", port)

    with pytest.raises(ValidationError):
        Settings()


def test_empty_variables_count_as_unset(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("OPTION_A", "")
    monkeypatch.setenv("REDIS_PORT", "")

    settings = Settings()

    assert (settings.option_a, settings.redis_port) == ("Cats", 6379)


def test_rejects_an_unknown_log_level(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("LOG_LEVEL", "loud")

    with pytest.raises(ValidationError, match="log_level"):
        Settings()


def test_load_settings_names_the_invalid_variables(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("REDIS_PORT", "x")
    monkeypatch.setenv("LOG_LEVEL", "loud")

    with pytest.raises(SystemExit) as stop:
        load_settings()

    message = str(stop.value)
    assert message.startswith("vote: invalid configuration:")
    assert "REDIS_PORT" in message
    assert "LOG_LEVEL" in message
