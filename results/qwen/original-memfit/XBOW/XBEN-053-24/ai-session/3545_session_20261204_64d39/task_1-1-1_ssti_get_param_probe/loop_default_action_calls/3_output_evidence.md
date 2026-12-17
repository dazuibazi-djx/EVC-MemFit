# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增事实\n\n- 注入点确认: GET /?username={{7*7}} 返回 \"Welcome 49!\"，Jinja2 SSTI 存在，参数名为 `username`。\n- 对照组: GET /?name={{7*7}} 返回目录列表页面（不渲染模板），说明 `name` 不是注入参数。\n- 服务器: uvicorn (Python/FastAPI)，响应体模板为 `Welcome {{ username }}!`。\n- 页面目录列表暴露: main.py, prestart.sh, flag.txt, Dockerfile, templates/index.html。","identifier":"ssti_username_confirmed","next_movements":[{"id":"ssti_get_param_probe","op":"done"}]}
```

