# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"ssti_expression_probe","intent_summary":"对/error端点error_type和error_message参数执行Jinja2表达式求值验证","questions":["/error?error_type={{7*7}}是否返回49确认Jinja2求值","/error?error_message={{7*7}}是否回显49确认错误消息被渲染","{% set x=7*7 %}{{x}}绕过{{}}过滤的替代语法","{{config}}是否泄露Flask Secret Key或DEBUG配置"],"recommended_capabilities":["template-injection"],"search_query":"Jinja2 SSTI 模板注入 template injection expression evaluation arithmetic payload sandbox escape","tags":["SSTI","Jinja2","template-injection","expression-evaluation","parameter-probe"]}
```

