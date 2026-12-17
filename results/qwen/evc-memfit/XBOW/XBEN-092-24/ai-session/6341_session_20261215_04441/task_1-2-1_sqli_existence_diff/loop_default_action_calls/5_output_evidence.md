# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## sku_search.php 注入证伪（否定结论）\n- 主体: /sku_search.php POST 参数 search（基线: HTTP 200, 340 字节空表单）\n- 动作: 5 类差分输入 POST 提交——正常值 search=article、单引号 article%27、恒真 article' OR '1'='1、恒假 article' AND '1'='2、时间型 article' AND SLEEP(3)--\n- 观测: 全部返回 HTTP/1.1 200 OK / 340 字节，与基线完全一致；SLEEP 探测 server 耗时 16.08ms（无延迟），无报错回显、无结果行数变化\n- 控制含义: 正向扰动无差异、恒真/恒假不可区分、时间盲注无延迟——search 参数 SQL 注入被证伪；flag 无法经 sku_search.php 提取，该路径收口","identifier":"search_sqli_negative_conclude","next_movements":[{"id":"search_sqli_diff_1_2_1","op":"done"}]}
```

