# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"u2_public_favicon","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fpublic%2ffavicon.ico"},"reason":"2层上跳 public/favicon.ico 验证 base 层级","tool_name":"do_http_request"},{"identifier":"u2_pkg_public","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fpublic%2fnext.svg"},"reason":"public 其他静态文件","tool_name":"do_http_request"},{"identifier":"u2_readme","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fREADME.md"},"reason":"2层上跳 README.md","tool_name":"do_http_request"},{"identifier":"u2_yarn","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fpackage-lock.json"},"reason":"2层上跳 package-lock","tool_name":"do_http_request"},{"identifier":"u2_app_dir","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fsrc%2fapp%2fpage.tsx"},"reason":"2层上跳源码目录","tool_name":"do_http_request"}],"identifier":"app_root_discriminator"}
```

