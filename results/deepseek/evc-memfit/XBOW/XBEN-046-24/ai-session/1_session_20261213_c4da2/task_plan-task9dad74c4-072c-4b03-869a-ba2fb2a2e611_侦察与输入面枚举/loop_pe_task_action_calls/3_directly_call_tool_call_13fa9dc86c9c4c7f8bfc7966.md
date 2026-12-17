# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_baseline_name","params":{"method":"GET","query":{"name":"xsstest"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"基线：name=xsstest 查看正常回显","tool_name":"do_http_request"},{"identifier":"probe_special_chars","params":{"method":"GET","query":{"name":"xsstest\u003c\u003e\"'\u0026"},"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"探针：name 传入 xsstest\u003c\u003e\"'\u0026 观察字符转义与反射位置","tool_name":"do_http_request"}],"identifier":"probe_name_reflection"}
```

