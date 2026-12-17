# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"probe_enum","outcome":"resolved","reason":"8 组变体实测：POST /page 与 POST /page?name= 均 405 (Allow: HEAD, OPTIONS, GET)；/page/?name= 404；name[]=probe9137 与 Name=probe9137 均 200/902B 但未回显（服务端只认小写 name 且不接受数组语法）；name=probe9137%00 与 name=probe9137\u0026submit=Submit 正常回显于 value 属性。确认唯一有效输入点就是 GET /page?name=，页面仅 GET 方法。","refs":["call_00_5mct351iasv2vbkticglwevt"]}],"current":"context_confirm"}}
```

