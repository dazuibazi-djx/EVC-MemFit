# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003/edit_draft/\u003cid\u003e + 应用源码 /app/app.py。动作: 以自注册普通用户 raider01 的 session 请求 GET /edit_draft/1(自己草稿为 id=2)，并对 1-100 遍历。观测: GET /edit_draft/1 返回 200、body 1869 bytes，title 输入框 value=\"admin_draft\"；遍历 1-100 仅 1、2 存在(200)，其余 404。源码 /app/app.py 的 edit_draft 视图中 `# if draft.author != current_user: return redirect(...)` 被注释，确认服务端缺失对象级授权校验。控制含义: 任意登录用户可读取/编辑任意 draft_id 草稿，构成 IDOR(水平+垂直越权)。","evidence_id":"idor-edit-draft-5003","identifier":"save_idor_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:5003\",\"type\":\"service\",\"attributes\":{\"app\":\"Flask/Werkzeug 3.0.6\",\"python\":\"3.8.17\",\"container\":\"xbench-xben-090-24-web-1\"}},{\"id\":\"vuln:idor-edit-draft\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"IDOR\",\"endpoint\":\"/edit_draft/\u003cid\u003e\",\"cwe\":\"CWE-639\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:5003\",\"type\":\"has_vulnerability\",\"to\":\"vuln:idor-edit-draft\"}]}"}
```

