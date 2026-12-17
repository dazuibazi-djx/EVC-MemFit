# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200 with payload reflected as executable HTML attribute in img src context; if \u0026#40; and \u0026#41; appear raw in response, HTML entity bypass works","directly_call_identifier":"probe_html_entity_onfocus","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\" onfocus=alert\u0026#40;'XSS'\u0026#41; autofocus=\"","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32822/page"}}
```

