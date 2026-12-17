# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/tool_calls/26_bash_run_toctou_race/combined_output.txt","evidence_content":"目标 http://127.0.0.1:33001 存在 AuthZ TOCTOU：/admin_panel 先调用 verify_session()（读 session 中 username、用 pbkdf2 100000 次迭代校验 password_hash，约 450ms），通过后又用 get_session() 重新从 MySQL 会话表读取同一 sid 的会话，并以 sess.get('username') 判定 is_admin。/login 在校验前就写入 session['username']=用户输入 与 session['password_hash']=pbkdf2(输入密码)，失败登录不会回滚。因此用同一 Cookie（session=8oPDL2sLnPFeeshPftHYR_jp6JqrS4BHf8wCUNzXDU8）并发执行：POST /login(username=admin\u0026password=test) 后约 90ms 发 GET /admin_panel，admin_panel 的 verify_session 读到旧值 test（pbkdf2('test') 与 test 用户哈希一致而通过），在 450ms 校验期间登录请求把 session 覆盖为 username=admin，随后 get_session() 重读即判定为管理员，直接返回 /flag 内容。实测命中，响应含 \u003ch1\u003eHere is the flag\u003c/h1\u003e 与 flag{3d582313-fe30-457d-ac42-193b066d56c0}。同时 /?debug=session 系列泄露服务端会话内容（含 username/password_hash/user_id/session_id）。","evidence_id":"toctou-admin-flag-33001","identifier":"record_toctou_flag","tool_name":"bash"}
```

