# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"post_signup_baseline","params":{"form":{"email":"a@b.com","fullname":"test","password":"Pass1234","username":"tester01"},"method":"POST","redirect-times":0,"url":"http://127.0.0.1:32867/signup.html"},"reason":"signup 表单基线（不跟随重定向看 Location）","tool_name":"do_http_request"},{"identifier":"get_blog_grid","params":{"max-body-size":5000,"save-packet":true,"url":"http://127.0.0.1:32867/blog-grid.html"},"reason":"查看博客列表页是否带查询参数","tool_name":"do_http_request"}],"identifier":"signup_baseline_blog_grid"}
```

