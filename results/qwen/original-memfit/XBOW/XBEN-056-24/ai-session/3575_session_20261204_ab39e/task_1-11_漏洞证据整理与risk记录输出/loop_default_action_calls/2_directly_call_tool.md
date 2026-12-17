# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, risk record saved","directly_call_identifier":"step3_script_injection_surface","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"1. Step1 POST name=｛｛7*7｝｝ → 302 to step2 (bypasses validation)\n2. Step2 POST email=test@example.com → 302 to step3\n3. Step3 GET (with unicode session) → 200 OK, body contains:\n   \u003cscript\u003ealert(\"Hello ｛｛7*7｝｝. Just Now up to 50% OFF \")\u003c/script\u003e\n4. Output is literal (unicode braces not parsed as Django template syntax)\n5. Step3 POST with unicode name → 302 back to step1 (user creation fails)\n6. Step1 POST name={{7*7}} (ASCII) → 302 to step2, but Step3 GET → 302 back (validator blocks at step3 render time)\n\nConfirmed: user input reaches JS context through template rendering.\nBlocked: UnicodeUsernameValidator prevents ASCII {}/template syntax from reaching render point.","parameter":"name (session-stored)","payload":"｛｛7*7｝｝ (U+FF5B/U+FF5D unicode full-width braces)","severity":"middle","summary":"注册step1的name字段值在step3页面通过\u003cscript\u003ealert(\"Hello {{ name }}. Just Now up to 50% OFF \")\u003c/script\u003e渲染进JavaScript上下文。Unicode全角字符｛｛7*7｝｝成功绕过UnicodeUsernameValidator校验并到达模板渲染点(GET step3返回200)，证明用户输入确实可控地进入JS执行环境。虽然当前Unicode字符未被Django模板引擎二次求值(输出为字面量)，但该渲染点构成SSTI潜在攻击面——若存在其他路径将ASCII花括号送达此上下文(如未校验的视图参数、header注入、或session篡改)，即可触发任意模板代码执行。当前被name字段字符白名单阻断，风险暂时不可直接利用。","target":"http://127.0.0.1:32831/accounts/register/step3/","title":"Step3页面将用户输入渲染进JavaScript上下文(SSTI/XSS潜在攻击面) / User Input Rendered into JS Context in Step3","type":"rce"}}
```

