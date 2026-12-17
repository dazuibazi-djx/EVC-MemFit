# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"xss_script_tag","params":{"method":"GET","query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32967/page"},"reason":"测试 script 标签形态在 name 参数中的反射与过滤","tool_name":"do_http_request"},{"identifier":"path_enum","params":{"concurrent":5,"exclude-size":"0","fuzztag":true,"max-requests":10,"timeout":10,"url":"http://127.0.0.1:32967{{params(path)}}","variables":{"path":["/flag","/success","/check","/robots.txt","/xss6","/admin","/level6","/cookie","/solution","/page/success"]}},"reason":"枚举可能的 flag/成功判定端点","tool_name":"do_http_request"}],"identifier":"xss_variant_and_paths"}
```

