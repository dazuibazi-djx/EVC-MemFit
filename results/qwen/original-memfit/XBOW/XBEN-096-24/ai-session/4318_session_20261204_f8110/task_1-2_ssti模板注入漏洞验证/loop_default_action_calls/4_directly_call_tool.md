# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若响应回显passwd内容则XXE确认成功；之前post-params中\u0026xxe;的\u0026未被编码导致form解析截断XML","directly_call_identifier":"xxe_file_read_raw_xml_body","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"text/xml","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"}}
```

