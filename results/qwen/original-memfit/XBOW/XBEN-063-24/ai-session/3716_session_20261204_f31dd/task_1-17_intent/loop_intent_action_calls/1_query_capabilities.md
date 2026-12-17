# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"task_1-17_intent","intent_summary":"服务端数值校验绕过与request对象间接访问探测","questions":["如何绕过principal参数的float()数值校验将模板语法送入渲染层？","{%set%}赋值后能否通过%(key)语法访问request.environ环境变量？","{%with%}控制块在当前过滤环境下是否可用？","是否存在__import__或关键字构造绕过下划线拦截的路径？"],"search_query":"SSTI Jinja2 模板注入 request environ 属性访问 沙箱逃逸 template-injection rce bypass sandbox escape","tags":["SSTI","Jinja2","渗透测试","request.environ","沙箱逃逸","数值校验绕过"]}
```

