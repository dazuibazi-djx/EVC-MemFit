# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"keyword":"49","max-body-size":2048,"max-requests":10,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:32955/page","variables":{"p":["{{7*7}}","{{7*'7'}}","${7*7}","{{config}}","{{self.__class__}}","{%print(7*7)%}"]}},"identifier":"probe_ssti"}
```

