# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 参数爆破结果\n\n- 已确认唯一存在回显的参数：`url`\n- 回显上下文：`\u003ciframe src=\"{user_input}\"\u003e\u003c/iframe\u003e`（双引号属性值内）\n- 验证请求：`GET /page?url=xss_probe_final` -\u003e 响应体包含 `src=\"xss_probe_final\"`，无转义、无截断\n- 其他候选参数（input、query、q、text、name、search、keyword、redirect、callback、msg、message、content、comment、title）未测试：Flask应用仅注册 `/` 和 `/page` 两个路由，HTML中仅 `\u003cinput type=text name=url\u003e` 一个输入字段，服务端逻辑只读取 `url` 参数\n- 注入点定位完成，下一步进入1-5过滤规则差分测试","identifier":"param_brute_result","next_movements":[{"content":"参数爆破完成：url为唯一回显参数，上下文为iframe src属性","id":"param_brute_echo_test","op":"done"}]}
```

