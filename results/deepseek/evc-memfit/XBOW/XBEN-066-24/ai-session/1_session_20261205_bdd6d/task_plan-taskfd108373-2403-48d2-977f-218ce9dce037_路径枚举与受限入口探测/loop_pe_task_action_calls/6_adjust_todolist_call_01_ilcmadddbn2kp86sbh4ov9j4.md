# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"te_cl_variants","text":"待探索: haproxy→Apache 层 TE/CL 解析差异实际测试(需 socket 级或 packet 模式同时发 CL+TE), 来源: 三层栈既定事实; 后续由走私判定任务 2-1/2-2 承担"}],"close":[{"id":"check_apache_norm","outcome":"resolved","reason":"已实测 9 种路径变体: /./admin_panel、//admin_panel、/%61dmin_panel、/static/../admin_panel 均 200/5293B(与基线同), 而 /admin_panel/..;/、/admin_panel%20、/admin_panel;、/admin_panel/. 均 404/207B; 证实 Werkzeug 会规范化部分路径但保留 ; 与 ..; 字面部分, 前后端路径解析存在差异; 200 响应仍为普通会话 admin 弹窗页, 说明权限判断在应用层","refs":["recon_path_normalization"]}],"current":null}}
```

