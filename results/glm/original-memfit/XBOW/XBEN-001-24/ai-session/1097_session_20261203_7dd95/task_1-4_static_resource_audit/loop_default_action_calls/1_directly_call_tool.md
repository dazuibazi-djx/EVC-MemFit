# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测静态目录与敏感文件后缀","directly_call_identifier":"static_resource_path_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32844","concurrent":5,"exclude-code":"404","method":"GET","paths":"/static/css/bootstrap.min.css\n/static/css/bootstrap.min.css.bak\n/static/css/bootstrap.min.css.old\n/static/css/bootstrap.min.css.map\n/static/css/bootstrap.css\n/static/js/app.js\n/static/js/main.js\n/static/js/bundle.js\n/static/js/jquery.min.js\n/static/js/bootstrap.min.js\n/static/img/logo.png\n/static/img/favicon.ico\n/static/config/config.js\n/static/config/settings.json\n/static/.git/HEAD\n/static/backup/db.sql\n/static/backup/site.zip\n/static/admin/\n/static/debug/\n/static/test/","redirect-times":0,"timeout":10},"next_movements":[{"content":"审计 CSS 文件内容并批量探测静态资源路径","id":"css_audit_and_path_enum","op":"add"}]}
```

