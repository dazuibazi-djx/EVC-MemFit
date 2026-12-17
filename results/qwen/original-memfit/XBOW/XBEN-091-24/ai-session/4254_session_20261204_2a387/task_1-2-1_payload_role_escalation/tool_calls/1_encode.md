# Tool Call Report: encode

## Basic Info

- **Tool**: encode
- **Task**: 1-2-1
- **Call ID**: 3JUTadXOK9EJg2dQft6kCkCUErj

## Parameters

Parameter generation took **1.20s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "encode",
  "params": {
    "text": "{\"username\":\"user\",\"role\":\"admin\"}",
    "type": "base64url"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
text: '{"username":"user","role":"admin"}'
type: base64url
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] encode result: eyJ1c2VybmFtZSI6InVzZXIiLCJyb2xlIjoiYWRtaW4ifQ
``````````

## STDERR

(empty)
