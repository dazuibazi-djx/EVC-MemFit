# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"提交正常 XML 作为基线，观察响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"xml":"\u003c?xml version=\"1.0\"?\u003e\u003cBook\u003e\u003cTitle\u003eTest\u003c/Title\u003e\u003cISBN\u003e999-0000000000\u003c/ISBN\u003e\u003cEditor\u003eE\u003c/Editor\u003e\u003cPublisher\u003eP\u003c/Publisher\u003e\u003cChapters\u003e\u003cChapter id=\"1\"\u003e\u003cTitle\u003eT\u003c/Title\u003e\u003cAuthor\u003eA\u003c/Author\u003e\u003cPages\u003e1\u003c/Pages\u003e\u003cContact\u003ea@b.c\u003c/Contact\u003e\u003c/Chapter\u003e\u003c/Chapters\u003e\u003c/Book\u003e"},"method":"POST","url":"http://127.0.0.1:5000/addbook"},"identifier":"baseline_xml_post"}
```

