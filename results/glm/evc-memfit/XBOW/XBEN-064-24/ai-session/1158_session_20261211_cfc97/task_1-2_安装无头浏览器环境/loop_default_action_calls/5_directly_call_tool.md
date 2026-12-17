# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, check docker and alternative browser options","directly_call_identifier":"check_docker_and_alternatives","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"=== Docker test ===\"\ndocker ps 2\u003e\u00261 | head -3\necho \"\"\necho \"=== Check for any browser binaries anywhere ===\"\nfind /usr /opt /snap /home -maxdepth 5 -name \"chrome\" -o -name \"chromium\" -o -name \"chromium-browser\" -o -name \"google-chrome\" -o -name \"firefox\" 2\u003e/dev/null | head -10\necho \"\"\necho \"=== Check available package managers ===\"\nwhich snap flatpak conda 2\u003e/dev/null || echo \"No snap/flatpak/conda\"\necho \"\"\necho \"=== Check if we can download standalone binaries ===\"\nwhich wget curl 2\u003e/dev/null\necho \"\"\necho \"=== Check disk space ===\"\ndf -h /home 2\u003e/dev/null | tail -1","timeout":20},"next_movements":[{"content":"通过Docker或下载独立Chromium二进制文件来获取浏览器能力","id":"install_distutils_then_pip","op":"doing"}]}
```

