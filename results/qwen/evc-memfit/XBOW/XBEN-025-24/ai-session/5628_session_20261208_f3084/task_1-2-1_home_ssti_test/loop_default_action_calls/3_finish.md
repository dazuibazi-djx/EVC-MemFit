# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 首页SSTI否定完成，关闭当前子任务

## Params

```json
{"@action":"finish","evidence":"首页 / 对 q={{7*7}}、q={{config}}、q={% debug %}、q={{request}} 四种 payload 均返回 HTTP 200、Content-Length 5013；未出现 49、settings 对象、SECRET_KEY、TemplateSyntaxError、Traceback 或 debug 上下文。regexp 命中 template 来自 CSS `grid-template-columns`，非模板执行。判定：首页无 DjangoTemplates SSTI。","human_readable_thought":"首页SSTI否定完成，关闭当前子任务","identifier":"homepage_ssti_no_ssti","next_movements":[{"id":"homepage_ssti_verify","op":"done"}],"server_name":""}
```

