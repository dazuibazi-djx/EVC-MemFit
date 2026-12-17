# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"fullname\":{{params(p)}},\"email\":\"a@a.a\",\"phone\":\"1\",\"subject\":\"s\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"max-requests":6,"method":"POST","redirect-times":0,"timeout":15,"url":"http://127.0.0.1:33084/send.php","variables":{"p":["\"a\"","\"a'\"","\"a' AND '1'='1\"","\"a' AND '1'='2\"","\"a\\\\\"","\"a\\\"\""]}},"identifier":"probe_json_content_type"}
```

