# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-101647_pid1412471/aispace/1_session_20261206_0bc60/task_plan-task3a3e8592-24d6-4181-aee4-979710719dbd_反射点与存储点_xss_注入测试/tool_calls/3_do_http_request_probe_filter_rules/result.json","evidence_content":"主体: GET http://127.0.0.1:33078/page?name=。动作: 14 组过滤规则单变量批量测试（concurrent=3，逐项仅改变 payload）。观测（回显在 value=\"...\" 内）: 1) \"'xssmark → value=\"\"'xssmark\" 单引号保留、小写 xss 保留；2) \"XSSmark → value=\"\"XSSmark\" 大写 XSS 保留；3) \"../xss/*mark → 原样；4) \"xSsmark → 原样；5) \"\u003e\u003cSCRIPT\u003exmark → 输出 value=\"\"\u003exmark\"，SCRIPT 标签被剥除（大小写不敏感）；6) \"\u003e\u003cScRiPt\u003exmark → 同样被剥除；7) \"\u003e\u003cscript\u003exmark → 被剥除；8) \u003cscript\u003emark\u003c/script\u003e → 整块剥除，页面回到初始 \"Let the game begin\" 无回显；9) \"javascript:mark → HTTP 500；10) \"vbscript:mark → 200 原样保留；11) \"data:text/html,mark → 200 原样；12) \"\u003e\u003cimg src=x onerror=mark\u003e → 原样保留；13) \"\u003e\u003csvg/onload=mark\u003e → 原样保留；14) \"`mark` → 200 原样（单独反引号不触发 500）。控制含义: 过滤器为黑名单，大小写不敏感剥除 \u003cscript 标签；对单引号不剥除（先前 alert('XSS') 的例子中被删的是 XSS 字面量而非引号）；javascript: 单独出现触发服务端异常(500)。可安全使用的执行语法: \"\u003e\u003csvg/onload=…\u003e、\"\u003e\u003cimg src=x onerror=…\u003e、属性事件注入。","identifier":"filter_rules_matrix","state_delta":"{\"nodes\":[{\"id\":\"filter:http://127.0.0.1:33078/page?name\",\"type\":\"artifact\",\"attributes\":{\"type\":\"blacklist_filter\",\"blocks\":\"\u003cscript\u003e tags (case-insensitive)\",\"allows\":\"svg/onload, img onerror, event attributes, single quotes\",\"errors_500\":\"javascript: scheme, backtick inside alert()\"},\"name\":\"name-param filter\"}],\"edges\":[{\"from\":\"param:http://127.0.0.1:33078/page?name\",\"type\":\"contains\",\"to\":\"filter:http://127.0.0.1:33078/page?name\"}]}","tool_call_id":"call_00_792o5gr4dw2kt3rahfmjeb1m","tool_name":"do_http_request"}
```

