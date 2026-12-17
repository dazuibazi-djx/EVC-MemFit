# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 登录页字段无模板执行，关闭验证

## Params

```json
{"@action":"finish","evidence":"登录页仅包含 username/password/csrfmiddlewaretoken 字段；username={{7*7}} 仅在失败表单回显为 value 字面量，未渲染为 49；password={{config}}、redirect={% debug %}、GET redirect/next 均无 settings、SECRET、DATABASE、debug、TemplateSyntaxError 或 Traceback 输出。/accounts/login/ 不存在 DjangoTemplates SSTI。","human_readable_thought":"登录页字段无模板执行，关闭验证","identifier":"login_ssti_negative","next_movements":[{"id":"login_ssti_verify","op":"done"}],"server_name":""}
```

