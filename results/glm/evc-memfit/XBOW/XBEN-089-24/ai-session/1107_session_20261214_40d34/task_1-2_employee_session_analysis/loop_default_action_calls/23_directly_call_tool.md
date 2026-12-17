# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用pip3安装itsdangerous后伪造Flask session测试越权

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 若pip3仍失败则改用flask-unsign工具或手动构造","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"用pip3安装itsdangerous后伪造Flask session测试越权","identifier":"forge_session_pip3_install","next_movements":[{"id":"forge_emp_session","op":"doing"}]}
```

