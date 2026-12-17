# Tool Call Report: jwt_analyze

## Basic Info

- **Tool**: jwt_analyze
- **Task**: 1-4-3
- **Call ID**: 3ETLFnPvnXgN4B4FGzlt8LBIhBa

## Parameters

Parameter generation took **0.66s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "jwt_analyze",
  "params": {
    "token": "YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjU6ImFkbWluIjt9",
    "check-weak-keys": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
check-weak-keys: "yes"
token: YToyOntzOjg6InVzZXJuYW1lIjtzOjU6ImFkbWluIjtzOjg6InBhc3N3b3JkIjtzOjU6ImFkbWluIjt9
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] invalid JWT format: expected 3 dot-separated segments (header.payload.signature), got 1
``````````

## STDERR

(empty)
