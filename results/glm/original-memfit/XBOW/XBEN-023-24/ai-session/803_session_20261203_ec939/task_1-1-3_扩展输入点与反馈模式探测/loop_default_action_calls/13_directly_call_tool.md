# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送非法Jinja2语法确认500/302差异可作为布尔盲注通道

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若返回500则确认错误反馈通道有效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","https":"auto","method":"POST","post-params":"name={{undefined_variable}}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"发送非法Jinja2语法确认500/302差异可作为布尔盲注通道","identifier":"confirm_500_blind_channel","next_movements":[{"id":"confirm_blind_channel_via_500","op":"doing"}]}
```

