# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/delete对name参数的处理与报错回显，同时探测/list?status与session载体变体，得到否定/肯定结论后收口","directly_call_identifier":"delete_endpoint_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"\u003c|TOOL_PARAM_headers_[current-nonce]|\u003e\nCookie: bookmarks=W3sibmFtZSI6InB3biIsInVybCI6Imh0dHA6Ly9leGFtcGxlLmNvbSJd; user=c5d5831d22424551a7a0ccd378939311\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\n\u003c|TOOL_PARAM_headers_END_[current-nonce]|\u003e","method":"GET","query-params":"name=pwn","redirect-times":0,"regexp-match":"(?i)error|exception|traceback|flag|secret|deleted|not found","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/delete"}}
```

