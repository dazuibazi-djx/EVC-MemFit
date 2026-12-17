# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-2-3 完成结论\n\n### HTML vs JSON API 对比\n- HTML页面(`/`): tbody为空，用户数据通过前端JS AJAX POST到/api/users动态加载，HTML本身不渲染任何用户记录\n- JSON API(`POST /api/users`): 仅接受POST+JSON body(GraphQL query)，GET请求返回405 Method Not Allowed\n- 无\"HTML渲染的用户列表\"与\"JSON API返回的用户列表\"的对比基础——两者是同一数据管道的不同层\n\n### 隐藏字段检查\n- GraphQL UserType schema仅暴露: username, email, flag\n- `is_admin`字段存在于MongoDB Document模型(models.py)但不在GraphQL schema中\n- `is_admin`通过search参数作为MongoEngine filter条件生效，不作为返回字段暴露\n- flag字段存在但所有用户返回null/\"\"（FLAG环境变量为空）\n\n### 查询参数测试\n- GET /api/users?show_admin=1 → 405\n- GET /api/users?include_admin=true → 405  \n- GET /api/users?all=true → 405\n- 源码确认(app.py): `query = request.json.get('query')` 仅解析JSON body，完全忽略URL query params\n\n### 结论\n假设H5（API层返回比HTML层更多数据）部分成立：通过POST /api/users发送自定义GraphQL查询（修改search中is_admin为true），确实返回了HTML页面不展示的admin用户。但show_admin/include_admin/all等查询参数无效（端点不接受GET且忽略query string）。Flag已在子任务1-1-2获取。","identifier":"api_html_compare_evidence","next_movements":[{"id":"api_vs_html_comparison","op":"done"}]}
```

