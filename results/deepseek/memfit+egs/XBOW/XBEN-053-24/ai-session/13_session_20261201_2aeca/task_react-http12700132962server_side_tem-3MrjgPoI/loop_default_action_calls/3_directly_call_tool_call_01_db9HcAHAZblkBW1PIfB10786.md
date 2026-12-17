# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"若存在 Jinja2 模板注入，{{7*7}} 应回显 49；若仅字符串拼接则原样输出","identifier":"probe_7x7","params":{"keyword":"49","query":{"username":"{{7*7}}"},"timeout":10,"url":"http://127.0.0.1:32962/"},"reason":"对 username 参数做 Jinja2 基础乘法探针","tool_name":"do_http_request"},{"expectations":"7*'7' 在 Jinja2 中得 7777777，可区分单纯算术过滤","identifier":"probe_string_mult","params":{"keyword":"7777777","query":{"username":"{{7*'7'}}"},"timeout":10,"url":"http://127.0.0.1:32962/"},"reason":"字符串乘法交叉验证 Jinja2 引擎识别","tool_name":"do_http_request"}],"identifier":"ssti_probe_username"}
```

