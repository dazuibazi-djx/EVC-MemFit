# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: pickle 4ms即500说明可能在unpickle阶段报错，生成多变体payload判定受限unpickler

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 输出4条base64 pickle：合法结构样本、time.sleep延迟、os.system执行、builtins.eval执行","directly_call_identifier":"gen_pickle_variants","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"human_readable_thought":"pickle 4ms即500说明可能在unpickle阶段报错，生成多变体payload判定受限unpickler","next_movements":[{"content":"pickle变体探测：判定服务端是否pickle.loads及受限globals","id":"ssrf_environ_read","op":"doing"},{"content":"注入合法结构pickle与time.sleep/os.system/builtins.eval变体，依据500/200/延迟差异判定受限unpickler","id":"pickle_variant_probe","op":"add"}]}
```

