# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测WordPress REST API posts端点是否存在未授权访问。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/404, record body size and keywords","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/wp-json/wp/v2/posts/"},"human_readable_thought":"探测WordPress REST API posts端点是否存在未授权访问。","identifier":"wp_rest_api_posts_probe"}
```

