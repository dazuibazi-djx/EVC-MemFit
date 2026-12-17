# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -i --max-time 8 --resolve skumodel:4455:127.0.0.1 http://skumodel:4455/ ; echo '---TRANSFER---'; curl -s -i --max-time 8 --resolve skumodel:4455:127.0.0.1 http://skumodel:4455/sku_transfer | head -40","timeout":30},"identifier":"curl_internal_service_resolve"}
```

