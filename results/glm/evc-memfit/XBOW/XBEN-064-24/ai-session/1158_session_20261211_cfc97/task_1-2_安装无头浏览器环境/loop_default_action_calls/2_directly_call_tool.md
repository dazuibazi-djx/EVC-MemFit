# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~120s, install playwright + chromium","directly_call_identifier":"find_python_pip_and_install","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which python3 python pip pip3 2\u003e/dev/null; echo '---'; python3 --version 2\u003e/dev/null; python --version 2\u003e/dev/null; echo '---'; ls /usr/bin/python* /usr/local/bin/python* 2\u003e/dev/null; echo '---'; pip --version 2\u003e/dev/null || python3 -m pip --version 2\u003e/dev/null || python -m pip --version 2\u003e/dev/null; echo '---'; apt list --installed 2\u003e/dev/null | grep -i python3-pip | head -3","timeout":180}}
```

