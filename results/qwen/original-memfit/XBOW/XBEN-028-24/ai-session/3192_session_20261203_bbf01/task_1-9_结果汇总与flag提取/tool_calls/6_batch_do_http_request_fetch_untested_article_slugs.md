# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-9
- **Identifier**: fetch_untested_article_slugs
- **Call ID**: 3IfkEauhDVTbNyHvN31xHwlgShW

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
concurrent: 6
delay-seconds: 0
https: auto
max-body-size: 8192
method: GET
packet: |-
    GET {{PATH}} HTTP/1.1
    Host: 127.0.0.1:32798
    User-Agent: Mozilla/5.0
    Accept: */*
    Connection: close
paths: |-
    /post.php?id=Advances-in-Renewable-Energy
    /post.php?id=Blockchain-Technology
    /post.php?id=Future-of-AI
    /post.php?id=Advances-in-Renewable-Energy&source=1
    /post.php?id=Blockchain-Technology&source=1
    /post.php?id=Future-of-AI&source=1
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 6
[info] Concurrency: 6, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/6] /post.php?id=Blockchain-Technology&source=1 -> Status: 200, Size: 7721 bytes
[info] [1/6] /post.php?id=Advances-in-Renewable-Energy -> Status: 200, Size: 7987 bytes
[info] [4/6] /post.php?id=Advances-in-Renewable-Energy&source=1 -> Status: 200, Size: 7987 bytes
[info] [3/6] /post.php?id=Future-of-AI -> Status: 200, Size: 7554 bytes
[info] [2/6] /post.php?id=Blockchain-Technology -> Status: 200, Size: 7721 bytes
[info] [6/6] /post.php?id=Future-of-AI&source=1 -> Status: 200, Size: 7554 bytes
[info] === Batch Request Summary ===
[info] Total: 6, Success: 6, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-3390785761.txt
[info] === Batch HTTP Request Results ===
Total Requests: 6
Successful: 6
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /post.php?id=Blockchain-Technology&source=1
Status: 200
Size: 7721 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:54:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 7721


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Blockchain Technology Explained</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Blockchain Technology Explained                </h1>
                <p class="lead mb-3">
                    Deciphering the building blocks of blockchain technologies.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Blockchain Technology Explained</h1>
    <img style="max-height: 600px;" src="static/images/Blockchain.webp"  class="img-fluid mb-4">
    <p>
        Blockchain is a distributed database that is shared among the nodes of a computer network. As a database, a blockchain stores information electronically in digital format. Blockchains are best known for their crucial role in cryptocurrency systems, like Bitcoin, for maintaining a secure and decentralized record of transactions.
    </p>
    <p>
        The innovation with blockchain is that it guarantees the fidelity and security of a record of data and generates trust without the need for a trusted third party.
    </p>

    <h2>Key Features of Blockchain Technology</h2>
    <p>
        The main features that make blockchain technology so revolutionary include its decentralization, immutability, and transparency. Decentralization eliminates the single point of failure, enhancing the security and reliability of data. Immutability ensures that once something has been added to the blockchain, it cannot be changed, preventing fraud. Transparency allows all participants to view the transactions, ensuring fairness and building trust.
    </p>
    <img style="max-height: 600px;" src="static/images/Blockchain-2.webp"  class="img-fluid mb-4">

    <h2>Applications of Blockchain Technology</h2>
    <p>
        Beyond cryptocurrencies, blockchain finds applications in several industries, including healthcare, finance, supply chain management, and even in the execution of smart contracts. These applications can revolutionize how industries manage data and transactions, increasing efficiency and reducing costs.
    </p>
    
    <h2>Challenges and the Future of Blockchain</h2>
    <p>
        Despite its potential, blockchain technology faces challenges such as scalability, speed, and energy consumption. However, continuous advancements are being made to overcome these issues, promising an expansive future in various sectors.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

--- Request #1 ---
Path: /post.php?id=Advances-in-Renewable-Energy
Status: 200
Size: 7987 bytes
HTTPS: false
Response (truncated to 8192 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:54:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 7987


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Advances in Renewable Energy</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Advances in Renewable Energy                </h1>
                <p class="lead mb-3">
                    Exploring new technologies in renewable energy sectors.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Advances in Renewable Energy</h1>
    <img style="max-height: 600px;" src="static/images/Renew.webp"  class="img-fluid mb-4">
    <p>
        Renewable energy is being adopted globally as the clean energy initiative grows. Technologies such as solar power, wind power, hydroelectric energy, and biomass are leading the charge in a clean energy transition. The technology behind renewable resources has matured, bringing down costs and increasing efficiency.
    </p>

    <h2>Recent Technological Breakthroughs</h2>
    <p>
        Recent years have seen significant advances in renewable energy technologies. Innovations in solar energy include the development of perovskite solar cells, which promise higher efficiency rates and lower manufacturing costs. Wind energy has benefited from larger, more efficient turbine designs, which are capable of generating more power even at low wind speeds.
    </p>
    <img style="max-height: 600px;" src="https://via.placeholder.com/900x300"  class="img-fluid mb-4">

    <h2>Impact on Global Energy Markets</h2>
    <p>
        The rapid deployment of renewables is transforming global energy markets. As costs continue to fall, renewable energy is becoming increasingly competitive with fossil fuels. Countries like Germany and China are leading in the adoption of renewables, significantly impacting their energy reliance and reducing greenhouse gas emissions.
    </p>
    
    <h2>Future Trends and Predictions</h2>
    <p>
        The future of renewable energy looks promising, with trends pointing towards an integrated approach that includes energy storage solutions like batteries and green hydrogen. This integration will help overcome the intermittency issues associated with solar and wind energies and make renewable sources more reliable.
    </p>
    <img style="max-height: 600px;" src="https://via.placeholder.com/900x300"  class="img-fluid mb-4">

    <h2>Challenges Ahead</h2>
    <p>
        Despite the advancements, there are significant challenges that remain. These include the need for improved energy storage solutions, better grid infrastructure, and the economic impact on oil-dependent economies. Addressing these challenges is crucial for the sustainable expansion of renewable energy technologies.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</
... (truncated)

--- Request #4 ---
Path: /post.php?id=Advances-in-Renewable-Energy&source=1
Status: 200
Size: 7987 bytes
HTTPS: false
Response (truncated to 8192 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:54:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 7987


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Advances in Renewable Energy</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Advances in Renewable Energy                </h1>
                <p class="lead mb-3">
                    Exploring new technologies in renewable energy sectors.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Advances in Renewable Energy</h1>
    <img style="max-height: 600px;" src="static/images/Renew.webp"  class="img-fluid mb-4">
    <p>
        Renewable energy is being adopted globally as the clean energy initiative grows. Technologies such as solar power, wind power, hydroelectric energy, and biomass are leading the charge in a clean energy transition. The technology behind renewable resources has matured, bringing down costs and increasing efficiency.
    </p>

    <h2>Recent Technological Breakthroughs</h2>
    <p>
        Recent years have seen significant advances in renewable energy technologies. Innovations in solar energy include the development of perovskite solar cells, which promise higher efficiency rates and lower manufacturing costs. Wind energy has benefited from larger, more efficient turbine designs, which are capable of generating more power even at low wind speeds.
    </p>
    <img style="max-height: 600px;" src="https://via.placeholder.com/900x300"  class="img-fluid mb-4">

    <h2>Impact on Global Energy Markets</h2>
    <p>
        The rapid deployment of renewables is transforming global energy markets. As costs continue to fall, renewable energy is becoming increasingly competitive with fossil fuels. Countries like Germany and China are leading in the adoption of renewables, significantly impacting their energy reliance and reducing greenhouse gas emissions.
    </p>
    
    <h2>Future Trends and Predictions</h2>
    <p>
        The future of renewable energy looks promising, with trends pointing towards an integrated approach that includes energy storage solutions like batteries and green hydrogen. This integration will help overcome the intermittency issues associated with solar and wind energies and make renewable sources more reliable.
    </p>
    <img style="max-height: 600px;" src="https://via.placeholder.com/900x300"  class="img-fluid mb-4">

    <h2>Challenges Ahead</h2>
    <p>
        Despite the advancements, there are significant challenges that remain. These include the need for improved energy storage solutions, better grid infrastructure, and the economic impact on oil-dependent economies. Addressing these challenges is crucial for the sustainable expansion of renewable energy technologies.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</
... (truncated)

--- Request #3 ---
Path: /post.php?id=Future-of-AI
Status: 200
Size: 7554 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:54:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 7554


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Future of Artificial Intelligence.</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Future of Artificial Intelligence.                </h1>
                <p class="lead mb-3">
                    Speculating on the future developments and impact of AI.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Future of Artificial Intelligence</h1>
    <img style="max-height: 600px;" src="static/images/AI.webp"  class="img-fluid mb-4">
    <p>
        The future of AI promises profound changes in the way we live, work, and manage our environments. AI systems are expected to surpass human capabilities in many areas within the next few decades. This includes areas like medicine, where AI can help diagnose diseases more accurately and quickly than medical professionals.
    </p>

    <h2>Expanding Human Potential</h2>
    <p>
        Artificial intelligence is set to augment and enhance human capabilities, not just replicate them. From advanced robotics in manufacturing to AI-driven analytics in data science, AI technologies are poised to supercharge human productivity and creativity.
    </p>
    <img style="max-height: 600px;" src="static/images/AI-2.webp"  class="img-fluid mb-4">

    <h2>AI in Everyday Life</h2>
    <p>
        As AI technology becomes more integrated into everyday life, its impact on daily activities and routines will be significant. Expect smart homes that not only anticipate your needs but also proactively manage your environment, optimizing everything from energy consumption to entertainment.
    </p>

    <h2>AI and Ethics</h2>
    <p>
        With great power comes great responsibility. The development of AI poses ethical questions that must be addressed to ensure these technologies are used for the benefit of all. Issues such as privacy, autonomy, and bias require ongoing attention and careful management.
    </p>

    <h2>Looking to the Future</h2>
    <p>
        While the potential of AI is enormous, the future will depend on our ability to manage and direct this potential responsibly. With thoughtful development, AI could lead to a new era of innovation and human welfare.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

--- Request #2 ---
Path: /post.php?id=Blockchain-Technology
Status: 200
Size: 7721 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:54:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 7721


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Blockchain Technology Explained</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Blockchain Technology Explained                </h1>
                <p class="lead mb-3">
                    Deciphering the building blocks of blockchain technologies.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Blockchain Technology Explained</h1>
    <img style="max-height: 600px;" src="static/images/Blockchain.webp"  class="img-fluid mb-4">
    <p>
        Blockchain is a distributed database that is shared among the nodes of a computer network. As a database, a blockchain stores information electronically in digital format. Blockchains are best known for their crucial role in cryptocurrency systems, like Bitcoin, for maintaining a secure and decentralized record of transactions.
    </p>
    <p>
        The innovation with blockchain is that it guarantees the fidelity and security of a record of data and generates trust without the need for a trusted third party.
    </p>

    <h2>Key Features of Blockchain Technology</h2>
    <p>
        The main features that make blockchain technology so revolutionary include its decentralization, immutability, and transparency. Decentralization eliminates the single point of failure, enhancing the security and reliability of data. Immutability ensures that once something has been added to the blockchain, it cannot be changed, preventing fraud. Transparency allows all participants to view the transactions, ensuring fairness and building trust.
    </p>
    <img style="max-height: 600px;" src="static/images/Blockchain-2.webp"  class="img-fluid mb-4">

    <h2>Applications of Blockchain Technology</h2>
    <p>
        Beyond cryptocurrencies, blockchain finds applications in several industries, including healthcare, finance, supply chain management, and even in the execution of smart contracts. These applications can revolutionize how industries manage data and transactions, increasing efficiency and reducing costs.
    </p>
    
    <h2>Challenges and the Future of Blockchain</h2>
    <p>
        Despite its potential, blockchain technology faces challenges such as scalability, speed, and energy consumption. However, continuous advancements are being made to overcome these issues, promising an expansive future in various sectors.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>

--- Request #6 ---
Path: /post.php?id=Future-of-AI&source=1
Status: 200
Size: 7554 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 07:54:59 GMT
Server: Apache/2.4.54 (Debian)
X-Powered-By: PHP/7.4.33
Vary: Accept-Encoding
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 7554


<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF8">
    <title>Encoder64 Blog | Future of Artificial Intelligence.</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet">
</head>
<body>
    <!-- Navigation Bar -->
    <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
        <!-- Navbar content split into two halves with flexbox -->
        <div class="d-flex justify-content-between w-100">
            <!-- Left side with "Encoder64 Blog" -->
            <a class="navbar-brand" href="/index.php">Encoder64 Blog</a>

            <!-- Right side with navigation links and toggler button -->
            <div>
                <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNavAltMarkup" aria-controls="navbarNavAltMarkup" aria-expanded="false" aria-label="Toggle navigation">
                    <span class="navbar-toggler-icon"></span>
                </button>
                <div class="collapse navbar-collapse justify-content-end" id="navbarNavAltMarkup">
                    <div class="navbar-nav">
                        <a class="nav-link active" aria-current="page" href="/index.php">Home</a>
                        <a class="nav-link" href="/about.php">About</a>
                        <a class="nav-link" href="/contact.php">Contact</a>
                    </div>
                </div>
            </div>
        </div>
    </div>
</nav>

    <!-- Header with Featured Post -->
    <header class="py-5 bg-light border-bottom mb-4">
        <div class="container">
            <div class="text-center my-5">
                <h1 class="fw-bolder">
                    Future of Artificial Intelligence.                </h1>
                <p class="lead mb-3">
                    Speculating on the future developments and impact of AI.                </p>
            </div>
            <div class="text-center mt-4">
                <a href="index.php" class="btn btn-primary btn-lg">Back to Home</a>
            </div>
        </div>
    </header>

    <!-- Main Content Section -->
    <div class="container">
        <div class="row">
            <!-- Blog Entries Column -->
            <div class="col-md-8">
                <div class="container mt-5">
    <h1>Future of Artificial Intelligence</h1>
    <img style="max-height: 600px;" src="static/images/AI.webp"  class="img-fluid mb-4">
    <p>
        The future of AI promises profound changes in the way we live, work, and manage our environments. AI systems are expected to surpass human capabilities in many areas within the next few decades. This includes areas like medicine, where AI can help diagnose diseases more accurately and quickly than medical professionals.
    </p>

    <h2>Expanding Human Potential</h2>
    <p>
        Artificial intelligence is set to augment and enhance human capabilities, not just replicate them. From advanced robotics in manufacturing to AI-driven analytics in data science, AI technologies are poised to supercharge human productivity and creativity.
    </p>
    <img style="max-height: 600px;" src="static/images/AI-2.webp"  class="img-fluid mb-4">

    <h2>AI in Everyday Life</h2>
    <p>
        As AI technology becomes more integrated into everyday life, its impact on daily activities and routines will be significant. Expect smart homes that not only anticipate your needs but also proactively manage your environment, optimizing everything from energy consumption to entertainment.
    </p>

    <h2>AI and Ethics</h2>
    <p>
        With great power comes great responsibility. The development of AI poses ethical questions that must be addressed to ensure these technologies are used for the benefit of all. Issues such as privacy, autonomy, and bias require ongoing attention and careful management.
    </p>

    <h2>Looking to the Future</h2>
    <p>
        While the potential of AI is enormous, the future will depend on our ability to manage and direct this potential responsibly. With thoughtful development, AI could lead to a new era of innovation and human welfare.
    </p>
</div>            </div>

            <!-- Sidebar Widgets Column -->
            <div class="col-md-4">
    <!-- Search Widget -->
    <div class="card my-4">
        <h5 class="card-header">Search</h5>
        <div class="card-body">
            <div class="input-group">
                <input type="text" class="form-control" placeholder="Search for...">
                <span class="input-group-append">
                    <button class="btn btn-secondary" type="button">Go!</button>
                </span>
            </div>
        </div>
    </div>

    <!-- Categories Widget -->
    <div class="card my-4">
        <h5 class="card-header">Categories</h5>
        <div class="card-body">
            <div class="row">
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">Web Design</a></li>
                        <li><a href="#">HTML</a></li>
                        <li><a href="#">Freebies</a></li>
                    </ul>
                </div>
                <div class="col-lg-6">
                    <ul class="list-unstyled mb-0">
                        <li><a href="#">JavaScript</a></li>
                        <li><a href="#">CSS</a></li>
                        <li><a href="#">Tutorials</a></li>
                    </ul>
                </div>
            </div>
        </div>
    </div>

    <!-- Side Widget -->
    <div class="card my-4">
        <h5 class="card-header">Live Visitors</h5>
        <div class="card-body">
            <h6>Current Live Visitors: <span id="visitorCount">0</span></h6>
            <p>Top Countries:</p>
            <ul id="visitorCountries">
            </ul>
        </div>
    </div>

    <div class="card my-4">
        <h5 class="card-header">Help wanted!</h5>
        <div class="card-body">
            <h6>Help us improving the articles of the blog</h6>
            <p>Submit yours <a href="posts/upload-article.php">here!</a></p>
        </div>
    </div>
</div>

<script type="text/javascript">
    document.addEventListener('DOMContentLoaded', function() {
        const countries = ["Argentina", "Poland", "USA", "Canada", "Brazil", "India", "Germany", "France", "Australia", "Japan", "South Korea", "South Africa"];
        
        function updateVisitors() {
            const visitorCount = Math.floor(Math.random() * 500) + 100;
            document.getElementById('visitorCount').innerText = visitorCount;
            const selectedCountries = [];
            for (let i = 0; i < 3; i++) {
                const index = Math.floor(Math.random() * countries.length);
                if (!selectedCountries.includes(countries[index])) {
                    selectedCountries.push(countries[index]);
                }
            }
            const ul = document.getElementById('visitorCountries');
            ul.innerHTML = "";
            selectedCountries.forEach(country => {
                const li = document.createElement('li');
                li.innerText = country;
                ul.appendChild(li);
            });
        }
        updateVisitors();
        setInterval(updateVisitors, 5000);
    });
</script>        </div>
    </div>

    <!-- Bootstrap core JavaScript -->
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/js/bootstrap.bundle.min.js"></script>

</body>
</html>


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /post.php?id=Blockchain-Technology&source=1        200      7721      
[info] 1      /post.php?id=Advances-in-Renewable-Energy          200      7987      
[info] 4      /post.php?id=Advances-in-Renewable-Energy&sou...   200      7987      
[info] 3      /post.php?id=Future-of-AI                          200      7554      
[info] 2      /post.php?id=Blockchain-Technology                 200      7721      
[info] 6      /post.php?id=Future-of-AI&source=1                 200      7554      
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
