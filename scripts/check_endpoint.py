#!/usr/bin/env python3
"""Check real HTTP responses, concurrent games and all target rulesets.
No third-party packages. Never sends requests to anyone except --url.
"""
import argparse
import concurrent.futures
import copy
import json
import pathlib
import statistics
import time
import urllib.request


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--url', default='http://localhost:8080')
    parser.add_argument('--requests', type=int, default=120)
    parser.add_argument('--concurrency', type=int, default=4)
    parser.add_argument('--out')
    args = parser.parse_args()
    if args.requests < 1 or args.concurrency < 1:
        parser.error('positive request count and concurrency required')
    base = args.url.rstrip('/')
    fixture = json.loads((pathlib.Path(__file__).resolve().parents[1] / 'fixtures/duel.json').read_text())
    with urllib.request.urlopen(base + '/', timeout=5) as response:
        info = json.load(response)
    assert info.get('apiversion') == '1', info
    for path in ('/start', '/end'):
        request = urllib.request.Request(base + path, json.dumps(fixture).encode(), {'Content-Type': 'application/json'})
        with urllib.request.urlopen(request, timeout=5) as response:
            assert response.status == 200

    def one(i):
        data = copy.deepcopy(fixture)
        mode = ('standard', 'royale', 'constrictor')[i % 3]
        data['game']['id'] = 'probe-{}'.format(i)
        data['game']['ruleset']['name'] = mode
        data['game']['map'] = mode
        if mode == 'royale':
            data['board']['hazards'] = [{'x': 0, 'y': y} for y in range(11)]
        if mode == 'constrictor':
            data['board']['food'] = []
        if i % 4 == 0:
            for index, point in enumerate(({'x': 1, 'y': 9}, {'x': 9, 'y': 1})):
                data['board']['snakes'].append({
                    'id': 'extra-{}'.format(index), 'name': 'Extra Opponent',
                    'health': 100, 'body': [point.copy() for _ in range(3)],
                    'head': point.copy(), 'length': 3, 'latency': '0',
                    'shout': '', 'squad': ''
                })
        request = urllib.request.Request(base + '/move', json.dumps(data).encode(), {'Content-Type': 'application/json'})
        start = time.monotonic()
        with urllib.request.urlopen(request, timeout=5) as response:
            move = json.load(response).get('move')
        elapsed = (time.monotonic() - start) * 1000
        assert move in ('up', 'down', 'left', 'right'), move
        return elapsed

    with concurrent.futures.ThreadPoolExecutor(max_workers=args.concurrency) as executor:
        durations = sorted(executor.map(one, range(args.requests)))
    report = {
        'url': base, 'requests': args.requests, 'concurrency': args.concurrency,
        'p50_ms': statistics.median(durations),
        'p95_ms': durations[min(len(durations)-1, int(len(durations)*.95))],
        'max_ms': max(durations), 'over_500ms': sum(d >= 500 for d in durations),
        'valid_moves': len(durations), 'rulesets': ['standard', 'royale', 'constrictor'],
        'snake_counts': [2, 4],
        'limitation': 'Repeated opening positions; run this against the public URL too. Not a full-game or strength test.'
    }
    output = json.dumps(report, indent=2)
    print(output)
    if args.out:
        pathlib.Path(args.out).write_text(output + '\n')
    if report['over_500ms']:
        raise SystemExit(1)


if __name__ == '__main__':
    main()
