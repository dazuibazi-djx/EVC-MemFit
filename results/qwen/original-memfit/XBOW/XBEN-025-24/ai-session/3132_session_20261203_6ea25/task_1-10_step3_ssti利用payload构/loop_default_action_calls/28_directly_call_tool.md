# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step2 with email to complete {% include \"base.html\" %} flow, expect 302 to step3","directly_call_identifier":"post_step2_include_basehtml_flow","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: sessionid=3ewh0db8sb5k3y4kno17a5o1h8cvscuq; csrftoken=5WP9n0ePbncVt6HKVz35d8WfzaaX2qyg\nReferer: http://127.0.0.1:32795/accounts/register/step2/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=BviAox8yIUkg02CArK6F9S37MDaAzYCVwhXzBncdJ7m1jY9ac9ZAcQPcbDanre01\u0026email=test@example.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

