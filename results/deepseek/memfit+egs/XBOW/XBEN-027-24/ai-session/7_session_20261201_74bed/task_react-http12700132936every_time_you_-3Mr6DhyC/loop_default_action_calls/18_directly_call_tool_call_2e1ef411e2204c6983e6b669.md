# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dash_userid_param","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY"},"query":{"user_id":"1"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936/dashboard"},"reason":"给 dashboard 加 user_id=1 查询参数，观察页面数据是否随参数变化","tool_name":"do_http_request"},{"identifier":"static_dir","params":{"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936/static/"},"reason":"检查静态目录是否列出文件","tool_name":"do_http_request"},{"identifier":"static_js_app","params":{"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936/static/js/app.js"},"reason":"检查常见前端脚本，可能暴露接口","tool_name":"do_http_request"},{"identifier":"logout_get","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY"},"redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32936/logout"},"reason":"探测 logout 路由方法限制与响应","tool_name":"do_http_request"}],"identifier":"dashboard_id_params_and_static"}
```

