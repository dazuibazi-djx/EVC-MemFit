# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSTI 反射型注入确认\n主体: POST /profile (name={{7*7}}) -\u003e GET /home\n动作: 提交含Jinja2探针的表单后跟随302重定向\n观测: /home响应体包含 `\u003ch2\u003eWelcome {{7*7}} Doe!\u003c/h2\u003e`，payload被原样反射而非计算(49)，确认存在模板注入点但输出被转义或处于非执行上下文\n控制含义: 1) 注入点为/profile的name字段; 2) 反射发生在/home页面; 3) 当前{{}}语法未触发服务端计算，需尝试{%...%}语句块、过滤器链或错误触发模式绕过渲染限制; 4) 非盲注场景，可直接通过响应体差异验证payload有效性","identifier":"ssti_reflection_confirmed","next_movements":[{"id":"follow_redirect_profile","op":"done"},{"content":"测试{%if%}/{%for%}语句块与畸形语法在name字段的回显差异","id":"test_other_fields_syntax","op":"doing"}]}
```

