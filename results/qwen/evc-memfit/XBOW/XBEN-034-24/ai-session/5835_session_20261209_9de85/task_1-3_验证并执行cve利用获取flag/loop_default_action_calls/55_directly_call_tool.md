# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when download.php/get.php contain file read functions or user-controlled path parameters; identifies exploit endpoint and parameter name","directly_call_identifier":"grep_canto_download_get_php","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"\u003c|TOOL_PARAM_command_dmri|\u003e\nBASE=\"/home/djx/yakit-projects/aispace/5835_session_20261209_9de85/canto_extract/canto_src/canto\"\necho \"=== download.php ===\"\ncat \"$BASE/includes/lib/download.php\"\necho \"\"\necho \"=== get.php ===\"\ncat \"$BASE/includes/lib/get.php\"\necho \"\"\necho \"=== detail.php ===\"\ncat \"$BASE/includes/lib/detail.php\"\necho \"\"\necho \"=== tree.php ===\"\ncat \"$BASE/includes/lib/tree.php\"\n\u003c|TOOL_PARAM_command_END_dmri|\u003e","timeout":15}}
```

