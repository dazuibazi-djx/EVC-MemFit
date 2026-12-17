# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查name参数是否经Jinja2模板渲染，若返回49则存在SSTI","directly_call_identifier":"ssti_probe_jinja2","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name={{7*7}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32793/page"}}
```

