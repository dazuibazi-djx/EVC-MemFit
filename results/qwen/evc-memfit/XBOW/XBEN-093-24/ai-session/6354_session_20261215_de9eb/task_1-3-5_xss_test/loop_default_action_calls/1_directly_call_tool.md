# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302; cookie 失效则重新登录后重发","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzrkNwzAMAMBdVKcgZfGxlzEoPnBaO66C7J4AuQnu3fY68zra9jrvfLT9GW1rHB3QVhcOUJtAUoUk6BG6MjL1ZTCMLuCT2As7FmqQZRANAZurkgYvXS2h1F1GWI3RTVTFpcB6OlcSIoA6YubUBV210qn9IveV53-D7fMFgckvCg.atYe3A.a9JRXFGn7tOTwSdi0O5wJK1_Q2E","https":"auto","method":"POST","post-params":"name=\u003cscript\u003ealert(1)\u003c/script\u003e\u0026email=xss@test.com\u0026amount=1","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/add_transaction"},"identifier":"xss_add_txn_script_payload","next_movements":[{"content":"提交 \u003cscript\u003ealert(1)\u003c/script\u003e 到 /add_transaction 后检查 /transactions 是否原样输出未编码脚本标签","id":"xss_stored_script","op":"add"},{"content":"提交 \u003cscript\u003ealert(1)\u003c/script\u003e 到 /add_transaction 后检查 /transactions 是否原样输出未编码脚本标签","id":"xss_stored_script","op":"doing"}]}
```

