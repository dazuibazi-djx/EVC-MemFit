# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-4
- **Identifier**: test_extraction_formula
- **Call ID**: 3If4E14bNNDM6pNwW88ZcsU14kP

## Parameters

Parameter generation took **9.04s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "do_http_request",
  "identifier": "test_extraction_formula",
  "params": {
    "url": "http://127.0.0.1:32793/amortization",
    "method": "GET",
    "query-params": "term=60+49*((7==7))",
    "headers": "Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA",
    "redirect-times": 0,
    "timeout": 10,
    "show-request": "yes",
    "https": "auto"
  },
  "call_expectations": "~3s, term=60+49*((7==7)) should evaluate to 109 (60+49*1), returning ~17610B body (109 rows). If True side works correctly, this confirms the exact blind extraction formula template. False case (7==8) should give 60 rows/10064B in a separate test."
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headers: 'Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA'
https: auto
method: GET
query-params: term=60+49*((7==7))
redirect-times: 0
show-request: "yes"
timeout: 10
url: http://127.0.0.1:32793/amortization
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32793/amortization)
[info] request packet (289 bytes):
GET /amortization?term=60%2B49%2A%28%287%3D%3D7%29%29 HTTP/1.1
Host: 127.0.0.1:32793
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36
Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTdPQ.pcqXVadE7yNZnhKD_PemOcW-fEA


[info] remote 127.0.0.1:32793 is open
[info] dns: 120ns, connect: 287.215µs, server: 5.869153ms, total: 18.102638ms
[info] response: HTTP/1.1 200 OK (body size: 17620)
[info] request packet [size:289] saved to /home/djx/yakit-projects/temp/http-request-3757977455.txt
[info] response packet [size:17860] saved to /home/djx/yakit-projects/temp/http-response-107238255.txt
[info] response packet (17860 bytes, truncated to 10KB):
HTTP/1.1 200 OK
Server: Werkzeug/3.1.8 Python/3.9.25
Date: Thu, 03 Dec 2026 02:09:54 GMT
Content-Type: text/html; charset=utf-8
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Connection: close
Content-Length: 17620


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Amortization Table</title>
    <i>This feature is not yet fully implented.</i>
    <style>
        table {
            width: 100%;
            border-collapse: collapse;
            margin-top: 20px;
        }
        th, td {
            border: 1px solid black;
            padding: 8px;
            text-align: center;
        }
    </style>
</head>
<body>
    <h2>Amortization Table</h2>
    <table id="paymentTable">
        <thead>
            <tr>
                <th>Payment Number</th>
                <th>Principal</th>
                <th>Interest</th>
            </tr>
        </thead>
        <tbody>
            
                <tr>
                    <td>1</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>2</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>3</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>4</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>5</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>6</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>7</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>8</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>9</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>10</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>11</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>12</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>13</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>14</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>15</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>16</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>17</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>18</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>19</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>20</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>21</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>22</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>23</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>24</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>25</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>26</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>27</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>28</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>29</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>30</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>31</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>32</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>33</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>34</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>35</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>36</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>37</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>38</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>39</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>40</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>41</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>42</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>43</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>44</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>45</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>46</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>47</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>48</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>49</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>50</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>51</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>52</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>53</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>54</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>55</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>56</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>57</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>58</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>59</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
            
                <tr>
                    <td>60</td>
                    <td>N/A</td>
                    <td>N/A</td>
                </tr>
... (truncated, full response saved to file)
``````````

## STDERR

(empty)
