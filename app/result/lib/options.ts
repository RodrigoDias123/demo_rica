// Names of the two options, read from the environment at request time.
export type Options = { optionA: string; optionB: string };

type Env = Record<string, string | undefined>;

export function getOptions(env: Env = process.env): Options {
  return {
    optionA: env.OPTION_A || "Cats",
    optionB: env.OPTION_B || "Dogs",
  };
}
