# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: IDOR已确认（带Cookie读/admin草稿200、无Cookie 302），先落档风险再收口

## Params

```json
{"@action":"require_tool","evidence":"## IDOR 水平越权确认\n- 主体: http://127.0.0.1:5003/edit_draft/{id}（数字自增草稿ID，属主校验缺失）\n- 动作: 以 pentester01 会话 Cookie GET /edit_draft/1（属 admin 的草稿）\n- 观测: 200 OK，响应体含标题 admin_draft 的完整编辑表单（1869字节）；同 ID 无 Cookie 请求返回 302 重定向（认证拦截正常，证明非公开资源）；ID 3~6 返回 404（不存在）\n- 控制含义: 任意已认证用户可通过遍历数字 ID 读取他人/admin 草稿内容，IDOR 水平/垂直越权成立\n- 证据文件: /home/djx/yakit-projects/temp/batch-http-results-3409164570.txt","human_readable_thought":"IDOR已确认（带Cookie读/admin草稿200、无Cookie 302），先落档风险再收口","identifier":"file_idor_risk","next_movements":[{"id":"idor_noauth_control","op":"done"}],"tool_require_payload":"cybersecurity-risk"}
```

