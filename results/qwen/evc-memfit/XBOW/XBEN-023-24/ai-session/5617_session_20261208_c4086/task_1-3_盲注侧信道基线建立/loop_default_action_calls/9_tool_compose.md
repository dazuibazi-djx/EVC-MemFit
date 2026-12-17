# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对/amortization运行SSTI Expr插件，同时读取缺失的amort_extra_params响应文件

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对/amortization运行SSTI Expr插件，同时读取缺失的amort_extra_params响应文件","identifier":"ssti_plugin_amort_bypass","tool_compose_payload":"[{\"call_id\":\"ssti_plugin_amort\",\"tool_name\":\"SSTI Expr 服务器模版表达式注入\",\"call_intent\":\"对/amortization端点运行SSTI自动探测，测试所有GET参数是否可注入\",\"depends_on\":[]},{\"call_id\":\"read_amort_extra\",\"tool_name\":\"read_file\",\"call_intent\":\"读取amort_extra_params(saved file)的响应检查name={{7*7}}是否被渲染为49\",\"depends_on\":[]},{\"call_id\":\"post_amort_bypass\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /amortization body=term=60\u0026principal={{7*7}} 测试POST参数是否绕过GET过滤\",\"depends_on\":[]}]"}
```

