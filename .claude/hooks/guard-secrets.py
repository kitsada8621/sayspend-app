#!/usr/bin/env python3
"""PreToolUse guard: block Claude from touching secret files or bypassing git safety.

Exit 2 blocks the tool call; stderr is shown to Claude.
"""
import json
import os
import re
import sys

SECRET_NAME = re.compile(
    r"""^(
        \.env(\..+)?                                  # .env, .env.local, .env.production ...
      | .+\.(pem|key|pfx|p12|ppk|jks|keystore|gpg|asc|pgp)
      | id_(rsa|ecdsa|ed25519)(\.pub)?
      | secrets\.json
      | appsettings\..+\.local\.json
      | credentials.*\.json
    )$""",
    re.IGNORECASE | re.VERBOSE,
)
ALLOWED_NAME = re.compile(r"^\.env\.example$", re.IGNORECASE)

B = r"""(?:^|[\s/'"=<>:;|&(])"""  # token boundary before a path
SECRET_IN_COMMAND = re.compile(
    B + r"""(
        \.env(?!\.example\b)(\.[\w.-]+)?\b
      | [\w.-]+\.(pem|pfx|p12|ppk|jks|keystore|gpg|pgp)\b
      | [\w.-]+\.key(?![\w(.])
      | id_(rsa|ecdsa|ed25519)\b
      | secrets\.json\b
      | usersecrets\b
    )""",
    re.IGNORECASE | re.VERBOSE,
)
DANGEROUS_COMMAND = [
    (re.compile(r"--no-verify\b"), "bypassing git hooks (--no-verify) is not allowed"),
    (re.compile(r"\bgit\s+commit\b[^;&|]*\s-[a-zA-Z]*n\b"), "bypassing git hooks (commit -n) is not allowed"),
    (re.compile(r"\bgit\s+push\b[^;&|]*(--force|--force-with-lease|\s-[a-zA-Z]*f\b|\s\+\S)"), "force push is not allowed"),
    (re.compile(r"\bgit\s+push\b[^;&|]*[\s:]main(\s|$|[;&|])"), "pushing to main is not allowed"),
    (re.compile(r"\bprintenv\b|(^|[;&|]\s*)env\s*($|[;&|])"), "dumping environment variables is not allowed"),
    (re.compile(r"\buser-secrets\s+list\b"), "reading user-secrets is not allowed"),
    (re.compile(r"\bgit\s+config\b.*core\.hooksPath"), "changing git hooks path is not allowed"),
]


def block(reason: str) -> None:
    print(f"Blocked by guard-secrets: {reason}. Secrets MUST come from environment variables; ask the user.", file=sys.stderr)
    sys.exit(2)


def check_path(path: str) -> None:
    name = os.path.basename(path.rstrip("/"))
    if name and SECRET_NAME.match(name) and not ALLOWED_NAME.match(name):
        block(f"access to secret file '{name}'")


def main() -> None:
    try:
        data = json.load(sys.stdin)
    except ValueError:
        block("unreadable hook input")
    tool = data.get("tool_name", "")
    tool_input = data.get("tool_input") or {}

    if tool == "Bash":
        command = tool_input.get("command", "")
        if SECRET_IN_COMMAND.search(command):
            block("command references a secret file")
        for pattern, reason in DANGEROUS_COMMAND:
            if pattern.search(command):
                block(reason)
        return

    for field in ("file_path", "notebook_path", "path"):
        value = tool_input.get(field)
        if isinstance(value, str):
            check_path(value)
    file_glob = tool_input.get("pattern") if tool == "Glob" else tool_input.get("glob")
    if isinstance(file_glob, str) and re.search(r"\.env(?!\.example)|\.(pem|key|pfx|p12)\b", file_glob):
        block("search targets secret files")


if __name__ == "__main__":
    main()
