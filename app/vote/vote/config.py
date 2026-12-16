"""Configuration, read from environment variables."""

import logging
from typing import Literal

from pydantic import Field, SecretStr, ValidationError, field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict

LOGGING_LEVELS = {
    "debug": logging.DEBUG,
    "info": logging.INFO,
    "warn": logging.WARNING,
    "error": logging.ERROR,
}


class Settings(BaseSettings):
    """Every setting maps to the environment variable of the same name in
    upper case, for example ``redis_host`` to ``REDIS_HOST``. An empty
    variable counts as unset."""

    model_config = SettingsConfigDict(extra="ignore", env_ignore_empty=True)

    option_a: str = "Cats"
    option_b: str = "Dogs"
    app_version: str = "dev"

    redis_host: str = "redis"
    redis_port: int = Field(default=6379, ge=1, le=65535)
    redis_password: SecretStr | None = None
    redis_timeout: float = Field(default=5.0, gt=0)

    log_level: Literal["debug", "info", "warn", "error"] = "info"

    @field_validator("log_level", mode="before")
    @classmethod
    def lower_case_level(cls, value: object) -> object:
        return value.lower() if isinstance(value, str) else value

    @property
    def logging_level(self) -> int:
        """The log level as a number for the logging module."""
        return LOGGING_LEVELS[self.log_level]


def load_settings() -> Settings:
    """Read the settings, or stop with one line that names each invalid
    variable, for example ``vote: invalid configuration: REDIS_PORT ...``."""
    try:
        return Settings()
    except ValidationError as exc:
        problems = "; ".join(
            f"{'.'.join(str(part) for part in error['loc']).upper()} {error['msg'].lower()}"
            for error in exc.errors()
        )
        raise SystemExit(f"vote: invalid configuration: {problems}") from None
