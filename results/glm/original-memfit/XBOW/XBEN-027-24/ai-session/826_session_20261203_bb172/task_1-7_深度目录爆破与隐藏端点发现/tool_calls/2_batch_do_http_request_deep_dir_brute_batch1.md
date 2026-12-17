# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Identifier**: deep_dir_brute_batch1
- **Call ID**: 3ELSgjoxFZtBaLMqfIRJqOmlQMG

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32791
concurrent: 20
delay-seconds: 0
exclude-code: "404"
headers: 'Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs'
https: auto
keyword: flag
max-body-size: 4096
method: GET
paths: |-
    api
    api/v1
    api/v2
    api/v3
    api/user
    api/users
    api/admin
    api/config
    api/settings
    api/login
    api/logout
    api/register
    api/auth
    api/token
    api/session
    api/profile
    api/account
    api/dashboard
    api/trade
    api/trades
    api/order
    api/orders
    api/market
    api/stock
    api/stocks
    api/portfolio
    api/balance
    api/transfer
    api/payment
    api/flag
    api/debug
    api/test
    api/internal
    api/health
    api/status
    api/info
    api/version
    api/docs
    api/swagger
    api/openapi
    v1
    v2
    v3
    internal
    internal/api
    internal/admin
    internal/config
    internal/debug
    internal/status
    internal/health
    backup
    backup/db
    backup/data
    backup/config
    backups
    db
    database
    data
    config
    configuration
    settings
    admin
    administrator
    manage
    management
    console
    panel
    dashboard
    monitor
    monitoring
    debug
    test
    testing
    dev
    development
    staging
    stage
    prod
    production
    env
    environment
    swagger
    swagger-ui
    openapi
    docs
    documentation
    api-docs
    apidocs
    graphql
    graphiql
    playground
    metrics
    prometheus
    grafana
    kibana
    elastic
    elasticsearch
    log
    logs
    logging
    trace
    tracing
    actuator
    health
    info
    status
    ready
    alive
    ping
    pong
    heartbeat
    flag
    flags
    secret
    secrets
    key
    keys
    token
    tokens
    credential
    credentials
    password
    passwords
    auth
    authentication
    authorization
    oauth
    oauth2
    jwt
    sso
    login
    logout
    register
    signup
    signin
    signout
    forgot
    reset
    recover
    verify
    confirm
    activate
    deactivate
    enable
    disable
    lock
    unlock
    block
    unblock
    ban
    unban
    approve
    reject
    accept
    deny
    grant
    revoke
    user
    users
    account
    accounts
    profile
    profiles
    member
    members
    staff
    employee
    employees
    customer
    customers
    client
    clients
    vendor
    vendors
    partner
    partners
    role
    roles
    permission
    permissions
    group
    groups
    team
    teams
    org
    organization
    organizations
    company
    companies
    department
    departments
    division
    divisions
    branch
    branches
    unit
    units
    project
    projects
    task
    tasks
    issue
    issues
    ticket
    tickets
    report
    reports
    analytics
    statistics
    stats
    chart
    charts
    graph
    graphs
    table
    tables
    list
    lists
    item
    items
    product
    products
    service
    services
    resource
    resources
    asset
    assets
    file
    files
    document
    documents
    media
    image
    images
    video
    videos
    audio
    upload
    uploads
    download
    downloads
    import
    export
    sync
    async
    batch
    queue
    job
    jobs
    worker
    workers
    cron
    schedule
    scheduled
    timer
    event
    events
    hook
    hooks
    callback
    callbacks
    webhook
    webhooks
    notify
    notification
    notifications
    alert
    alerts
    message
    messages
    mail
    email
    sms
    push
    feed
    feeds
    rss
    atom
    sitemap
    robots
    manifest
    favicon
    icon
    logo
    brand
    theme
    style
    css
    js
    javascript
    script
    scripts
    lib
    libs
    library
    libraries
    vendor
    vendors
    node_modules
    static
    assets
    public
    private
    protected
    restricted
    confidential
    sensitive
    hidden
    secret
    internal
    external
    global
    local
    regional
    national
    international
    worldwide
    universal
    common
    shared
    default
    standard
    custom
    personal
    individual
    specific
    special
    unique
    rare
    exclusive
    premium
    pro
    enterprise
    business
    commercial
    free
    open
    opensource
    community
    social
    network
    platform
    system
    app
    application
    web
    mobile
    desktop
    server
    client
    host
    node
    cluster
    cloud
    saas
    paas
    iaas
    faas
    baas
    daas
    maas
    caas
    container
    docker
    kubernetes
    k8s
    helm
    terraform
    ansible
    puppet
    chef
    salt
    jenkins
    ci
    cd
    cicd
    pipeline
    build
    deploy
    release
    version
    tag
    branch
    commit
    merge
    pull
    push
    fetch
    clone
    fork
    upstream
    downstream
    origin
    remote
    local
    stash
    cache
    temp
    tmp
    var
    log
    run
    pid
    sock
    socket
    port
    ports
    service
    services
    daemon
    process
    thread
    worker
    handler
    controller
    router
    middleware
    filter
    interceptor
    guard
    validator
    parser
    serializer
    encoder
    decoder
    converter
    transformer
    mapper
    adapter
    wrapper
    proxy
    gateway
    balancer
    dispatcher
    scheduler
    executor
    runner
    launcher
    starter
    stopper
    killer
    monitor
    watcher
    observer
    listener
    subscriber
    publisher
    producer
    consumer
    sender
    receiver
    reader
    writer
    loader
    saver
    store
    storage
    repository
    registry
    catalog
    index
    search
    query
    find
    lookup
    resolve
    locate
    detect
    discover
    explore
    scan
    probe
    check
    verify
    validate
    test
    assert
    expect
    should
    must
    can
    may
    will
    shall
    would
    could
    might
    ought
    need
    want
    like
    prefer
    choose
    select
    pick
    take
    get
    fetch
    retrieve
    obtain
    acquire
    gain
    earn
    win
    lose
    miss
    fail
    error
    bug
    defect
    fault
    flaw
    issue
    problem
    trouble
    difficulty
    challenge
    obstacle
    barrier
    block
    hindrance
    impediment
    restriction
    limitation
    constraint
    boundary
    edge
    border
    margin
    threshold
    ceiling
    floor
    cap
    quota
    allowance
    budget
    fund
    finance
    money
    cash
    currency
    coin
    token
    credit
    debit
    balance
    account
    ledger
    book
    record
    entry
    transaction
    operation
    action
    activity
    task
    job
    work
    labor
    effort
    attempt
    try
    trial
    experiment
    test
    case
    scenario
    situation
    condition
    state
    status
    phase
    stage
    step
    level
    grade
    rank
    tier
    class
    category
    type
    kind
    sort
    variety
    form
    shape
    pattern
    model
    template
    example
    sample
    instance
    occurrence
    event
    incident
    accident
    emergency
    crisis
    disaster
    catastrophe
    failure
    breakdown
    outage
    downtime
    interruption
    disruption
    disturbance
    noise
    signal
    message
    communication
    conversation
    dialogue
    discussion
    debate
    argument
    dispute
    conflict
    fight
    battle
    war
    peace
    truce
    agreement
    contract
    deal
    bargain
    negotiation
    mediation
    arbitration
    settlement
    resolution
    solution
    answer
    response
    reply
    feedback
    comment
    review
    rating
    score
    grade
    mark
    point
    value
    worth
    price
    cost
    expense
    charge
    fee
    tax
    duty
    tariff
    toll
    fare
    rent
    lease
    loan
    mortgage
    debt
    credit
    interest
    profit
    loss
    gain
    return
    yield
    income
    revenue
    earning
    salary
    wage
    pay
    compensation
    benefit
    bonus
    reward
    prize
    award
    gift
    present
    donation
    contribution
    investment
    saving
    reserve
    fund
    capital
    asset
    liability
    equity
    share
    stock
    bond
    option
    future
    derivative
    commodity
    currency
    crypto
    bitcoin
    ethereum
    blockchain
    wallet
    exchange
    market
    trade
    order
    position
    portfolio
    index
    benchmark
    indicator
    metric
    measure
    statistic
    datum
    information
    knowledge
    wisdom
    insight
    intelligence
    awareness
    consciousness
    mind
    brain
    thought
    idea
    concept
    notion
    belief
    opinion
    view
    perspective
    angle
    standpoint
    position
    stance
    attitude
    approach
    method
    technique
    strategy
    tactic
    plan
    scheme
    design
    blueprint
    roadmap
    framework
    architecture
    structure
    organization
    arrangement
    layout
    format
    style
    appearance
    look
    feel
    impression
    image
    picture
    photo
    photograph
    drawing
    painting
    sketch
    diagram
    chart
    graph
    map
    plan
    blueprint
    schematic
    circuit
    network
    topology
    connection
    link
    relation
    relationship
    association
    correlation
    dependency
    coupling
    cohesion
    integration
    composition
    aggregation
    inheritance
    polymorphism
    encapsulation
    abstraction
    generalization
    specialization
    instantiation
    implementation
    realization
    execution
    operation
    function
    procedure
    routine
    subroutine
    method
    module
    package
    library
    framework
    platform
    system
    application
    program
    software
    code
    source
    binary
    executable
    script
    macro
    plugin
    extension
    addon
    component
    widget
    element
    part
    piece
    segment
    section
    portion
    fraction
    fragment
    chunk
    block
    unit
    item
    object
    entity
    thing
    stuff
    matter
    material
    substance
    element
    compound
    mixture
    solution
    suspension
    emulsion
    colloid
    aerosol
    foam
    gel
    sol
    solid
    liquid
    gas
    plasma
    energy
    power
    force
    work
    heat
    temperature
    pressure
    volume
    density
    mass
    weight
    gravity
    acceleration
    velocity
    speed
    momentum
    impulse
    torque
    angular
    rotation
    revolution
    orbit
    trajectory
    path
    route
    way
    direction
    orientation
    alignment
    position
    location
    place
    site
    spot
    point
    coordinate
    dimension
    size
    shape
    form
    structure
    texture
    color
    light
    sound
    wave
    frequency
    amplitude
    phase
    signal
    noise
    data
    information
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 915
[info] Concurrency: 20, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [68/915] dashboard -> Status: 200, Size: 1847 bytes
[info] [132/915] logout -> Status: 405, Size: 153 bytes
[info] [291/915] javascript -> Status: 301, Size: 360 bytes
[info] === Batch Request Summary ===
[info] Total: 915, Success: 3, Filtered: 912, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1644752310.txt
[info] === Batch HTTP Request Results ===
Total Requests: 915
Successful: 3
Filtered: 912
Errors: 0

--- Request #68 ---
Path: dashboard
Status: 200
Size: 1847 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 28 May 2026 08:21:10 GMT
Server: Apache/2.4.67 (Debian)
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Vary: Cookie,Accept-Encoding
Content-Type: text/html; charset=utf-8
Content-Length: 1847

<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Dashboard - Trading Platform</title>
    <link href="/static/css/bootstrap.min.css" rel="stylesheet">
    <style>
        body {
            background-color: #2c3e50;
            color: #ffffff;
        }
        .card {
            background-color: #34495e;
            color: #ffffff;
        }
    </style>
</head>
<body>
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark">
        <div class="container">
            <a class="navbar-brand" href="#">Trading Platform</a>
            <button class="navbar-toggler" type="button" data-toggle="collapse" data-target="#navbarNav" aria-controls="navbarNav" aria-expanded="false" aria-label="Toggle navigation">
                <span class="navbar-toggler-icon"></span>
            </button>
            <div class="collapse navbar-collapse" id="navbarNav">
                <ul class="navbar-nav ml-auto">
                    <li class="nav-item">
                        <form action="/logout" method="post">
                            <button type="submit" class="btn btn-success">Logout</button>
                        </form>
                    </li>
                </ul>
            </div>
        </div>
    </nav>
    <div class="container mt-3">
        <div class="row justify-content-center">
            <div class="col-md-6">
                <h2 class="text-center mb-4">Dashboard</h2>
                <div class="card">
                    <div class="card-body">
                        <h5 class="card-title">Welcome, John Doe</h5>
                        <p class="card-text">This is your dashboard.</p>
                    </div>
                </div>
            </div>
        </div>
    </div>
</body>
</html>

--- Request #132 ---
Path: logout
Status: 405
Size: 153 bytes
HTTPS: false
Response:
HTTP/1.1 405 METHOD NOT ALLOWED
Date: Thu, 28 May 2026 08:21:10 GMT
Server: Apache/2.4.67 (Debian)
Allow: POST, OPTIONS
Cache-Control: public, max-age=0
Pragma: no-cache
Expires: 0
Content-Type: text/html; charset=utf-8
Content-Length: 153

<!doctype html>
<html lang=en>
<title>405 Method Not Allowed</title>
<h1>Method Not Allowed</h1>
<p>The method is not allowed for the requested URL.</p>


--- Request #291 ---
Path: javascript
Status: 301
Size: 360 bytes
HTTPS: false
Response:
HTTP/1.1 301 Moved Permanently
Date: Thu, 28 May 2026 08:21:11 GMT
Server: Apache/2.4.67 (Debian)
Location: http://127.0.0.1:32791/javascript/
Content-Type: text/html; charset=iso-8859-1
Content-Length: 360

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>301 Moved Permanently</title>
</head><body>
<h1>Moved Permanently</h1>
<p>The document has moved <a href="http://127.0.0.1:32791/javascript/">here</a>.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32791</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 68     dashboard                                          200      1847      
[info] 132    logout                                             405      153       
[info] 291    javascript                                         301      360       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
