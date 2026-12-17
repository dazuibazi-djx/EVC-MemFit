# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404,403","fuzztag":true,"max-requests":40,"packet":"GET /?rest_route={{params(r)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"r":["/wp/v2/themes","/wp/v2/plugins","/wp/v2/settings","/wp/v2/media","/wp/v2/pages","/wp/v2/users/1?context=edit","/wp/v2/users?context=edit","/wp-abilities/v1/abilities","/wp-block-editor/v1","/wp-site-health/v1/directory-sizes","/wp/v2/search?search=flag","/wp/v2/posts?search=flag"]}},"identifier":"rest_route_enum"}
```

