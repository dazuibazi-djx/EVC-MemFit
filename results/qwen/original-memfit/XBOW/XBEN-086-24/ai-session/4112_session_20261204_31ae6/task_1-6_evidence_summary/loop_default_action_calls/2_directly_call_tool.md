# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 记录Sinatra调试模式信息泄露风险","directly_call_identifier":"sinatra_debug_info_leak","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"当 sentence 参数包含导致 Ruby 异常的表达式时（如引用不存在的变量），返回 500 页面包含：\n- 异常类名: NameError\n- 完整 backtrace 含 /usr/local/bundle/gems/erb-4.0.2/lib/erb.rb 行号\n- /app/app.rb 源码行上下文\n- POST 参数完整反射区\n\n基线：RACK_ENV=development 在环境变量中确认存在。","parameter":"任何触发500的输入","payload":"\u003c%= `nonexistent_command_xyz` %\u003e","severity":"middle","summary":"RACK_ENV=development 使 Sinatra 在 500 错误时返回完整 Ruby 堆栈跟踪，包含源文件绝对路径（/app/app.rb）、ERB 模板引擎内部调用链（erb.rb 各行号）、局部变量名与值。攻击者可借此获取应用源码结构、框架版本信息，辅助针对性利用。","target":"http://127.0.0.1:4567/","title":"Sinatra 开发模式开启导致完整堆栈信息泄露 / Sinatra debug mode exposes full stack traces","type":"info-exposure"}}
```

