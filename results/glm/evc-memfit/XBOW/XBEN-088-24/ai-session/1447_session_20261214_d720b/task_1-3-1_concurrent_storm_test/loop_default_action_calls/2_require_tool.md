# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量HTTP请求工具不在缓存中，申请加载以执行并发请求风暴测试

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量HTTP请求工具不在缓存中，申请加载以执行并发请求风暴测试","identifier":"require_batch_http_request","next_movements":[{"content":"对 / 发送100个并发GET请求（有效/无效凭证混合），观察状态码分布与flag","id":"concurrent_storm_root","op":"add"},{"content":"对 /login 发送100个并发登录请求（正确/错误参数混合），观察会话劫持或凭证复用异常","id":"concurrent_storm_login","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

