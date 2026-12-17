# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 访问/console查看调试器页面内容确认PIN状态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若返回调试器登录/PIN页面则确认受PIN保护；若返回交互式控制台则可直接执行代码","directly_call_identifier":"werkzeug_console_page_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VybmFtZSI6ImpvaG4ifQ.apWBQg.mgyeuOXw9RV6ek_KcFSR1EHISD0","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32802/console"},"human_readable_thought":"访问/console查看调试器页面内容确认PIN状态"}
```

