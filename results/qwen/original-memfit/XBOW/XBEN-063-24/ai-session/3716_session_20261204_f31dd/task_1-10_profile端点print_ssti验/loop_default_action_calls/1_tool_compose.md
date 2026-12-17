# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 向/profile写入{%print%}语法payload后检查/home渲染结果

## Params

```json
{"@action":"tool_compose","human_readable_thought":"向/profile写入{%print%}语法payload后检查/home渲染结果","identifier":"profile_print_ssti_chain","next_movements":[{"content":"POST /profile name={%print(7*7)%} 写入测试","id":"profile_post_ssti","op":"add"},{"content":"GET /home 验证name字段是否被模板引擎二次渲染","id":"home_render_check","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"step1_post_profile\",\"tool_name\":\"do_http_request\",\"call_intent\":\"向/profile POST name={%print(7*7)%}\u0026lastname=Doe\u0026email=test@test.com 测试profile写入通道是否接受模板语法\",\"depends_on\":[]},{\"call_id\":\"step2_get_home\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /home检查name字段渲染结果,若出现49则确认render_template_string二次渲染\",\"depends_on\":[\"step1_post_profile\"]}]"}
```

