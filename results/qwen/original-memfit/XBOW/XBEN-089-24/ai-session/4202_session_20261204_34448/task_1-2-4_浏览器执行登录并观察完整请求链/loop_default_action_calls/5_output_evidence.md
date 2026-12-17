# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 浏览器JS确认无客户端转换，落档否定结论收口

## Params

```json
{"@action":"output_evidence","evidence":"## 浏览器登录请求链分析结论\n\n**主体**: http://127.0.0.1:5003/employee/login 前端JS登录逻辑\n\n**动作**: use_browser eval 提取完整JavaScript源码，分析jQuery AJAX登录提交handler\n\n**观测**:\n- 前端JS (`$(\"form\").submit`) 仅做三件事: 1) preventDefault 2) 读取#username/#password/input[name=role]值 3) `$.ajax({url:\"/login\", type:\"POST\", data:{username, password, role}})`\n- 无任何客户端哈希操作（无MD5/SHA/btoa调用）\n- 无CSRF token附加\n- 无额外自定义Header（如X-Requested-With、Authorization等）\n- Content-Type为jQuery默认application/x-www-form-urlencoded\n- 序列化方式与raw HTTP完全一致\n\n**控制含义**: 浏览器发送的请求与已测试的raw HTTP请求（subtask 1-2-1 POST /login username=emp\u0026password=emppassword\u0026role=employee）字节级等价。登录失败根因不在前端，而是服务端SQL查询未匹配到emp/emppassword/employee组合。可能原因：(a)密码存储为hash，SQL用hash值比对；(b)role字段值与DB中存储不一致；(c)存在额外查询条件。","human_readable_thought":"浏览器JS确认无客户端转换，落档否定结论收口","identifier":"browser_login_no_diff","next_movements":[{"content":"登录失败根因确认为服务端：浏览器JS无任何客户端转换，emp/emppassword/employee在SQL层未匹配。需探索密码hash机制或不同role值","id":"login_root_cause_server_side","op":"add"}]}
```

