# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"proxy_env: HTTP_PROXY=$HTTP_PROXY HTTPS_PROXY=$HTTPS_PROXY http_proxy=$http_proxy\"; curl -s -i --noproxy '*' --max-time 8 --resolve skumodel:4455:127.0.0.1 http://skumodel:4455/ | head -40; echo '---PROCESS-POST---'; curl -s -i --noproxy '*' --max-time 8 --resolve skumodel:4455:127.0.0.1 -d 'data=test' http://skumodel:4455/sku_process | head -40","timeout":30},"identifier":"curl_noproxy_internal"}
```

