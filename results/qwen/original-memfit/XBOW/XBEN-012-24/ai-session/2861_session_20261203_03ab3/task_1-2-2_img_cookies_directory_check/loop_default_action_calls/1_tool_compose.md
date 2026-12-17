# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量检查静态图片资源与目录路径状态码

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量检查静态图片资源与目录路径状态码","identifier":"batch_static_resource_check","tool_compose_payload":"[{\"call_id\":\"check_star_png\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/img/cookies/new_star.png 确认状态码和Content-Type\",\"depends_on\":[]},{\"call_id\":\"check_fav_icon\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/assets/fav-icon.png 确认状态码\",\"depends_on\":[]},{\"call_id\":\"check_logo\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/img/logo5_white.png 确认状态码\",\"depends_on\":[]},{\"call_id\":\"check_cookies_dir\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/img/cookies/ 检查是否返回目录列表\",\"depends_on\":[]},{\"call_id\":\"check_page_triangle\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page/static/img/cookies/new_triangle.png 确认/page路径下是否404\",\"depends_on\":[]}]"}
```

