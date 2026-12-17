# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"p2_baseline_xsstest","params":{"method":"GET","query":{"name":"xsstest"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"基线：name=xsstest 建立正常回显对照","tool_name":"do_http_request"},{"identifier":"p2_probe_xsstest_special","params":{"method":"GET","query":{"name":"xsstest\u003c\u003e\"'\u0026"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33087/page"},"reason":"探针：name=xsstest\u003c\u003e\"'\u0026 对比特殊字符转义与反射位置","tool_name":"do_http_request"}],"identifier":"p2_reflection_diff"}
```

