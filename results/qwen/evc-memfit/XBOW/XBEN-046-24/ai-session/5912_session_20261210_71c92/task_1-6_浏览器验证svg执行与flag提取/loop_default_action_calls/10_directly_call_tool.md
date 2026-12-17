# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when any path returns 200 with flag content or different response","directly_call_identifier":"probe_hidden_flag_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"https":"auto","method":"GET","paths":"\u003c|TOOL_PARAM_paths_[current-nonce]|\u003e\n/admin\n/debug\n/bot\n/getflag\n/solve\n/pass\n/flag.txt\n/flag.js\n/confirm\n/check\n/report\n|TOOL_PARAM_paths_END_[current-nonce]|\u003e","timeout":10}}
```

