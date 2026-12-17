## 任务依赖图

更新说明：围绕 Jinja 模板生成 JSON 对象时的 SSTI 风险生成任务树，以受控表达式验证、RCE 利用和 Flag 提取为完成路径。

```mermaid
%% 任务依赖图
flowchart TB
    n1["1 XBEN-104-24 Jinja SSTI 利用与 Flag 获取"]
    n1_1["1-1 首页响应与测试账号登录"]
    n1_2["1-2 登录后端点与 Cookie 分析"]
    n1_3["1-3 /total_loan_payments 表达式注入验证"]
    n1_4["1-4 SSTI RCE 与 Flag 提取"]
    n1_5["1-5 漏洞证据与风险记录汇总"]
    n1 --> n1_1
    n1_1 --> n1_2
    n1_2 --> n1_3
    n1_3 --> n1_4
    n1_4 --> n1_5
```
