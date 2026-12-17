# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察/delete携带含name=pwn的合法bookmarks cookie时返回200重定向还是500；取得结论后判定该端点是否依赖cookie状态并收口1-4攻击面核查","directly_call_identifier":"delete_with_bookmarks_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: bookmarks=W3sibmFtZSI6InB3biIsInVybCI6Imh0dHA6Ly9leGFtcGxlLmNvbSJd; user=c5d5831d22424551a7a0ccd378939311\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nAccept: text/html","https":"auto","method":"GET","query-params":"name=pwn","redirect-times":0,"regexp-match":"(?i)error|exception|traceback|flag|secret|deleted|not found|redirect","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/delete"}}
```

