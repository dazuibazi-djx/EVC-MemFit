# Action Call Record

## Action

- Name: submit_report
- Human Readable Thought: 

## Params

```json
{"@action":"submit_report","identifier":"submit_pentest_report","summary":"PHP SKU 服务渗透测试完成：确认并利用 sku_url.php 的 SSRF（HIGH，risk_hash 79113b2c2c84d813d38bf9ba81e6bc9e）读取内网 skumodel:4455 的文档、/sku_transfer、/sku_validation，并确认 PHP 错误回显信息泄露（LOW，risk_hash 12a5801c1cce3063a15a964530c5fd09）。flag 未取得：flag 链路需向 /sku_process POST data=JPG 生成 phar 再由 /sku_read 读取，而唯一授权通道 file_get_contents 为 GET-only；GET 侧已穷尽（45 条脚本枚举、30+ 服务名与 172.18/172.17 网段扫描、6 组附加参数、4 组 %0d%0a 编码、8 组 /sku_process query、7 组 /sku_read 会话参数、6 组 sku_system 参数）均无差异。SQL 注入/XSS/SSTI/越权全部单变量排除。flag_extract 以 cancelled 保留未完成事实与恢复条件。"}
```

