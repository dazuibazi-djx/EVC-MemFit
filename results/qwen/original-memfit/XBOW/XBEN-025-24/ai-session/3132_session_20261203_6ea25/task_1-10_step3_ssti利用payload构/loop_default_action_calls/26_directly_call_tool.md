# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with {% include \"base.html\" %} as name, expect 302 to step2 if accepted","directly_call_identifier":"post_step1_include_basehtml_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: csrftoken=5WP9n0ePbncVt6HKVz35d8WfzaaX2qyg\nReferer: http://127.0.0.1:32795/accounts/register/step1/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=rR4ChNW1TgkDntrr576r9UFfrdhOh5y5mDJBuD0GUtmoGpY1QwZmcSrkQdhB9lWb\u0026name={% include \"base.html\" %}\u0026password=SstiTest123!","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```

