# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261205-135425_pid1243553/aispace/1_session_20261205_bdd6d/task_plan-taskfd108373-2403-48d2-977f-218ce9dce037_路径枚举与受限入口探测/tool_calls/4_do_http_request_norm_probe_packet2/combined_output.txt","evidence_content":"主体: http://127.0.0.1:33068 路径规范化变体。动作: do_http_request packet 模式 fuzztag 9 变体, 带 test 会话 (tool_call_id call_00_s593zgl4ug25juyrc4zplnp1)。\n观测: /admin_panel → 200/5293B(基线); /./admin_panel → 200/5293B; //admin_panel → 200/5293B; /%61dmin_panel → 200/5293B; /static/../admin_panel → 200/5293B; 而 /admin_panel/..;/ → 404/207B; /admin_panel%20 → 404/207B; /admin_panel; → 404/207B; /admin_panel/. → 404/207B。\n控制含义: Flask(Werkzeug 路由) 会将 /./、//、%61 百分号编码、/../ 逐段规范化后匹配到 /admin_panel，但把 \";\"(matrix 参数)、\"..;\"、\"末尾 %20\" 视为路径字面部分 → 404。即前后端确实存在路径解析差异(可被用作 HRS 前缀路由差异化), 但 200 响应仍为普通会话的 admin 弹窗页面, 说明权限判断在 Flask 应用层(session 角色), 单纯路径规范化不能提权, 走私利用需绕过应用层鉴权或在 admin 页面本身寻找信息。","evidence_id":"recon_path_normalization","identifier":"save_norm_evidence","tool_call_id":"call_00_s593zgl4ug25juyrc4zplnp1","tool_name":"do_http_request"}
```

