# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200; check whether img onerror tag escaped; if 302 re-login once","directly_call_identifier":"xss_check_transactions_img_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzrkNwzAMAMBdVKcgZfGxlzEoPnBaO66C7J4AuQnu3fY68zra9jrvfLT9GW1rHB3QVhcOUJtAUoUk6BG6MjL1ZTCMLuCT2As7FmqQZRANAZurkgYvXS2h1F1GWI3RTVTFpcB6OlcSIoA6YubUBV210qn9IveV53-D7fMFgckvCg.atYgLw.lRcDLZcYQImt-tf_0pY9yS_ADGQ","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/transactions"},"next_movements":[{"content":"带cookie重发GET /transactions，检查img onerror payload是否未转义输出","id":"xss_stored_script","op":"doing"}]}
```

