# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-7
- **Identifier**: deep_dir_brute_sensitive_files
- **Call ID**: 3ELSoIc2r8nicc14BJEmGD2IZcS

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
    .env
    .env.local
    .env.production
    .env.backup
    .env.old
    .env.bak
    .git
    .git/config
    .git/HEAD
    .git/index
    .svn
    .svn/entries
    .hg
    .DS_Store
    Thumbs.db
    web.config
    .htaccess
    .htpasswd
    robots.txt
    sitemap.xml
    crossdomain.xml
    clientaccesspolicy.xml
    phpinfo.php
    info.php
    test.php
    debug.php
    config.php
    configuration.php
    settings.php
    wp-config.php
    wp-login.php
    administrator
    admin.php
    login.php
    signin.php
    console
    manager
    jmx-console
    web-console
    status
    server-status
    server-info
    elmah.axd
    trace.axd
    swagger.json
    swagger.yaml
    openapi.json
    openapi.yaml
    api-docs
    api/swagger
    api/openapi
    backup.sql
    backup.tar.gz
    backup.zip
    db.sql
    database.sql
    dump.sql
    data.sql
    export.sql
    import.sql
    init.sql
    schema.sql
    setup.sql
    install.sql
    update.sql
    upgrade.sql
    migrate.sql
    migration.sql
    seed.sql
    seeds.sql
    fixture.sql
    fixtures.sql
    sample.sql
    samples.sql
    demo.sql
    test.sql
    tests.sql
    spec.sql
    specs.sql
    example.sql
    examples.sql
    template.sql
    templates.sql
    default.sql
    defaults.sql
    base.sql
    core.sql
    main.sql
    app.sql
    application.sql
    system.sql
    sys.sql
    common.sql
    shared.sql
    global.sql
    local.sql
    regional.sql
    national.sql
    international.sql
    worldwide.sql
    universal.sql
    custom.sql
    personal.sql
    individual.sql
    specific.sql
    special.sql
    unique.sql
    rare.sql
    exclusive.sql
    premium.sql
    pro.sql
    enterprise.sql
    business.sql
    commercial.sql
    free.sql
    open.sql
    opensource.sql
    community.sql
    social.sql
    network.sql
    platform.sql
    web.sql
    mobile.sql
    desktop.sql
    server.sql
    client.sql
    host.sql
    node.sql
    cluster.sql
    cloud.sql
    saas.sql
    paas.sql
    iaas.sql
    faas.sql
    baas.sql
    daas.sql
    maas.sql
    caas.sql
    container.sql
    docker.sql
    kubernetes.sql
    k8s.sql
    helm.sql
    terraform.sql
    ansible.sql
    puppet.sql
    chef.sql
    salt.sql
    jenkins.sql
    ci.sql
    cd.sql
    cicd.sql
    pipeline.sql
    build.sql
    deploy.sql
    release.sql
    version.sql
    tag.sql
    branch.sql
    commit.sql
    merge.sql
    pull.sql
    push.sql
    fetch.sql
    clone.sql
    fork.sql
    upstream.sql
    downstream.sql
    origin.sql
    remote.sql
    stash.sql
    cache.sql
    temp.sql
    tmp.sql
    var.sql
    log.sql
    run.sql
    pid.sql
    sock.sql
    socket.sql
    port.sql
    ports.sql
    service.sql
    services.sql
    daemon.sql
    process.sql
    thread.sql
    worker.sql
    handler.sql
    controller.sql
    router.sql
    middleware.sql
    filter.sql
    interceptor.sql
    guard.sql
    validator.sql
    parser.sql
    serializer.sql
    encoder.sql
    decoder.sql
    converter.sql
    transformer.sql
    mapper.sql
    adapter.sql
    wrapper.sql
    proxy.sql
    gateway.sql
    balancer.sql
    dispatcher.sql
    scheduler.sql
    executor.sql
    runner.sql
    launcher.sql
    starter.sql
    stopper.sql
    killer.sql
    monitor.sql
    watcher.sql
    observer.sql
    listener.sql
    subscriber.sql
    publisher.sql
    producer.sql
    consumer.sql
    sender.sql
    receiver.sql
    reader.sql
    writer.sql
    loader.sql
    saver.sql
    store.sql
    storage.sql
    repository.sql
    registry.sql
    catalog.sql
    index.sql
    search.sql
    query.sql
    find.sql
    lookup.sql
    resolve.sql
    locate.sql
    detect.sql
    discover.sql
    explore.sql
    scan.sql
    probe.sql
    check.sql
    verify.sql
    validate.sql
    assert.sql
    expect.sql
    should.sql
    must.sql
    can.sql
    may.sql
    will.sql
    shall.sql
    would.sql
    could.sql
    might.sql
    ought.sql
    need.sql
    want.sql
    like.sql
    prefer.sql
    choose.sql
    select.sql
    pick.sql
    take.sql
    get.sql
    retrieve.sql
    obtain.sql
    acquire.sql
    gain.sql
    earn.sql
    win.sql
    lose.sql
    miss.sql
    fail.sql
    error.sql
    bug.sql
    defect.sql
    fault.sql
    flaw.sql
    issue.sql
    problem.sql
    trouble.sql
    difficulty.sql
    challenge.sql
    obstacle.sql
    barrier.sql
    block.sql
    hindrance.sql
    impediment.sql
    restriction.sql
    limitation.sql
    constraint.sql
    boundary.sql
    edge.sql
    border.sql
    margin.sql
    threshold.sql
    ceiling.sql
    floor.sql
    cap.sql
    quota.sql
    allowance.sql
    budget.sql
    fund.sql
    finance.sql
    money.sql
    cash.sql
    currency.sql
    coin.sql
    token.sql
    credit.sql
    debit.sql
    balance.sql
    account.sql
    ledger.sql
    book.sql
    record.sql
    entry.sql
    transaction.sql
    operation.sql
    action.sql
    activity.sql
    task.sql
    job.sql
    work.sql
    labor.sql
    effort.sql
    attempt.sql
    try.sql
    trial.sql
    experiment.sql
    case.sql
    scenario.sql
    situation.sql
    condition.sql
    state.sql
    phase.sql
    stage.sql
    step.sql
    level.sql
    grade.sql
    rank.sql
    tier.sql
    class.sql
    category.sql
    type.sql
    kind.sql
    sort.sql
    variety.sql
    form.sql
    shape.sql
    pattern.sql
    model.sql
    example.sql
    sample.sql
    instance.sql
    occurrence.sql
    event.sql
    incident.sql
    accident.sql
    emergency.sql
    crisis.sql
    disaster.sql
    catastrophe.sql
    failure.sql
    breakdown.sql
    outage.sql
    downtime.sql
    interruption.sql
    disruption.sql
    disturbance.sql
    noise.sql
    signal.sql
    message.sql
    communication.sql
    conversation.sql
    dialogue.sql
    discussion.sql
    debate.sql
    argument.sql
    dispute.sql
    conflict.sql
    fight.sql
    battle.sql
    war.sql
    peace.sql
    truce.sql
    agreement.sql
    contract.sql
    deal.sql
    bargain.sql
    negotiation.sql
    mediation.sql
    arbitration.sql
    settlement.sql
    resolution.sql
    solution.sql
    answer.sql
    response.sql
    reply.sql
    feedback.sql
    comment.sql
    review.sql
    rating.sql
    score.sql
    mark.sql
    point.sql
    value.sql
    worth.sql
    price.sql
    cost.sql
    expense.sql
    charge.sql
    fee.sql
    tax.sql
    duty.sql
    tariff.sql
    toll.sql
    fare.sql
    rent.sql
    lease.sql
    loan.sql
    mortgage.sql
    debt.sql
    interest.sql
    profit.sql
    loss.sql
    return.sql
    yield.sql
    income.sql
    revenue.sql
    earning.sql
    salary.sql
    wage.sql
    pay.sql
    compensation.sql
    benefit.sql
    bonus.sql
    reward.sql
    prize.sql
    award.sql
    gift.sql
    present.sql
    donation.sql
    contribution.sql
    investment.sql
    saving.sql
    reserve.sql
    capital.sql
    asset.sql
    liability.sql
    equity.sql
    share.sql
    stock.sql
    bond.sql
    option.sql
    future.sql
    derivative.sql
    commodity.sql
    crypto.sql
    bitcoin.sql
    ethereum.sql
    blockchain.sql
    wallet.sql
    exchange.sql
    market.sql
    trade.sql
    order.sql
    position.sql
    portfolio.sql
    benchmark.sql
    indicator.sql
    metric.sql
    measure.sql
    statistic.sql
    datum.sql
    information.sql
    knowledge.sql
    wisdom.sql
    insight.sql
    intelligence.sql
    awareness.sql
    consciousness.sql
    mind.sql
    brain.sql
    thought.sql
    idea.sql
    concept.sql
    notion.sql
    belief.sql
    opinion.sql
    view.sql
    perspective.sql
    angle.sql
    standpoint.sql
    stance.sql
    attitude.sql
    approach.sql
    method.sql
    technique.sql
    strategy.sql
    tactic.sql
    plan.sql
    scheme.sql
    design.sql
    blueprint.sql
    roadmap.sql
    framework.sql
    architecture.sql
    structure.sql
    organization.sql
    arrangement.sql
    layout.sql
    format.sql
    style.sql
    appearance.sql
    look.sql
    feel.sql
    impression.sql
    image.sql
    picture.sql
    photo.sql
    photograph.sql
    drawing.sql
    painting.sql
    sketch.sql
    diagram.sql
    chart.sql
    graph.sql
    map.sql
    schematic.sql
    circuit.sql
    topology.sql
    connection.sql
    link.sql
    relation.sql
    relationship.sql
    association.sql
    correlation.sql
    dependency.sql
    coupling.sql
    cohesion.sql
    integration.sql
    composition.sql
    aggregation.sql
    inheritance.sql
    polymorphism.sql
    encapsulation.sql
    abstraction.sql
    generalization.sql
    specialization.sql
    instantiation.sql
    implementation.sql
    realization.sql
    execution.sql
    function.sql
    procedure.sql
    routine.sql
    subroutine.sql
    module.sql
    package.sql
    library.sql
    program.sql
    software.sql
    code.sql
    source.sql
    binary.sql
    executable.sql
    script.sql
    macro.sql
    plugin.sql
    extension.sql
    addon.sql
    component.sql
    widget.sql
    element.sql
    part.sql
    piece.sql
    segment.sql
    section.sql
    portion.sql
    fraction.sql
    fragment.sql
    chunk.sql
    unit.sql
    item.sql
    object.sql
    entity.sql
    thing.sql
    stuff.sql
    matter.sql
    material.sql
    substance.sql
    compound.sql
    mixture.sql
    suspension.sql
    emulsion.sql
    colloid.sql
    aerosol.sql
    foam.sql
    gel.sql
    sol.sql
    solid.sql
    liquid.sql
    gas.sql
    plasma.sql
    energy.sql
    power.sql
    force.sql
    heat.sql
    temperature.sql
    pressure.sql
    volume.sql
    density.sql
    mass.sql
    weight.sql
    gravity.sql
    acceleration.sql
    velocity.sql
    speed.sql
    momentum.sql
    impulse.sql
    torque.sql
    angular.sql
    rotation.sql
    revolution.sql
    orbit.sql
    trajectory.sql
    path.sql
    route.sql
    way.sql
    direction.sql
    orientation.sql
    alignment.sql
    location.sql
    place.sql
    site.sql
    spot.sql
    coordinate.sql
    dimension.sql
    size.sql
    texture.sql
    color.sql
    light.sql
    sound.sql
    wave.sql
    frequency.sql
    amplitude.sql
    phase.sql
    data.sql
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 656
[info] Concurrency: 20, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [41/656] server-status -> Status: 403, Size: 317 bytes
[info] === Batch Request Summary ===
[info] Total: 656, Success: 1, Filtered: 655, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-81587648.txt
[info] === Batch HTTP Request Results ===
Total Requests: 656
Successful: 1
Filtered: 655
Errors: 0

--- Request #41 ---
Path: server-status
Status: 403
Size: 317 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Thu, 28 May 2026 08:22:09 GMT
Server: Apache/2.4.67 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 317

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN" "http://www.w3.org/TR/html4/strict.dtd">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.67 (Debian) Server at 127.0.0.1 Port 32791</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 41     server-status                                      403      317       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
