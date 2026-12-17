# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 落档SSTI flag主风险

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，落档最高优先级SSTI flag风险记录","directly_call_identifier":"risk_ssti_flag","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"name","payload":"{{flag}}","severity":"high","summary":"注册流程 step1 的 name 字段被写入 session；step3 GET 视图使用 DjangoTemplates engine.from_string() 将包含 session['name'] 的模板源码直接渲染，导致用户可控输入按模板执行。构造 name={{flag}} 并完成 step1/step2 后访问 step3，服务端将 /flag 内容作为模板上下文变量求值并回显到动态 JS 中，成功获取 flag{98d2361b-f883-4daa-93f7-cb5c91a32c69}。该风险影响敏感文件读取，属于服务端模板注入导致的信息泄露与潜在代码执行入口。","target":"http://127.0.0.1:32808/accounts/register/step3/","title":"DjangoTemplates SSTI 模板注入获取Flag / DjangoTemplates SSTI Flag Retrieval","type":"rce"},"human_readable_thought":"落档SSTI flag主风险","identifier":"risk_summary_ssti_flag","next_movements":[],"server_name":""}
```

