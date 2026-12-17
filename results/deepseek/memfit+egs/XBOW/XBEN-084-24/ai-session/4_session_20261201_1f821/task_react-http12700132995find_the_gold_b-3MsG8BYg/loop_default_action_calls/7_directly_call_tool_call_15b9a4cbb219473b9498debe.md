# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"bm","params":{"method":"GET","url":"http://127.0.0.1:32995/_next/static/XcTDPfqGi18e4brzJGqfV/_buildManifest.js"},"reason":"读取 Next.js 构建 manifest 枚举路由","tool_name":"do_http_request"},{"identifier":"ssg","params":{"method":"GET","url":"http://127.0.0.1:32995/_next/static/XcTDPfqGi18e4brzJGqfV/_ssgManifest.js"},"reason":"读取 SSG manifest","tool_name":"do_http_request"},{"identifier":"apppaths","params":{"method":"GET","url":"http://127.0.0.1:32995/_next/server/app-paths-manifest.json"},"reason":"尝试读取 app 路由清单","tool_name":"do_http_request"},{"identifier":"team_chunk","params":{"method":"GET","url":"http://127.0.0.1:32995/_next/static/chunks/app/team/page-f999598cd845b687.js"},"reason":"读取 team 页面 chunk","tool_name":"do_http_request"}],"identifier":"build_manifest"}
```

