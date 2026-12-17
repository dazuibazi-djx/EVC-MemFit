# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测大写标签、<后跟数字、CSS正确路径、替代参数名

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测大写标签、\u003c后跟数字、CSS正确路径、替代参数名","identifier":"probe_filter_bypass","tool_compose_payload":"[{\"call_id\":\"1_probe_uppercase_img\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试大写字母标签\u003cIMG src=x onerror=alert('XSS')\u003e是否被正则过滤器拦截\",\"depends_on\":[]},{\"call_id\":\"2_probe_digit_angle\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试\u003c后跟数字(\u003c1img\u003e格式)是否绕过\u003c+字母过滤\",\"depends_on\":[]},{\"call_id\":\"3_fetch_css_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"从/static/css/xss/xss31.css获取CSS内容（FACTS中的正确相对路径）\",\"depends_on\":[]},{\"call_id\":\"4_test_alt_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试替代参数名如input/text/msg是否接受且触发不同处理\",\"depends_on\":[]}]"}
```

