# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/"},"keyword":"49|Internal Server","max-requests":3,"query":{"error_message":"{{params(m)}}","error_type":"not_implemented.html"},"url":"http://127.0.0.1:32820/error","variables":{"m":["{{7*7}}","{{7*'7'}}","test"]}},"identifier":"ssti_error_message"}
```

