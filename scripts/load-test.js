/**
 * k6 Load Testing Script
 *
 * Install k6: https://k6.io/docs/getting-started/installation/
 * Run: k6 run scripts/load-test.js
 */

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');
const userCreationDuration = new Trend('user_creation_duration');

// Test configuration
export const options = {
  stages: [
    // Ramp up
    { duration: '30s', target: 10 },
    { duration: '1m', target: 50 },
    { duration: '1m', target: 100 },

    // Steady state
    { duration: '3m', target: 100 },

    // Peak load
    { duration: '1m', target: 200 },
    { duration: '2m', target: 200 },

    // Ramp down
    { duration: '30s', target: 50 },
    { duration: '30s', target: 0 },
  ],
  thresholds: {
    // 95% of requests should be below 200ms
    'http_req_duration': ['p(95)<200'],

    // Error rate should be below 1%
    'errors': ['rate<0.01'],

    // 95% of requests should succeed
    'http_req_failed': ['rate<0.05'],
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  // Test health endpoint
  testHealth();

  // Test user creation
  testUserCreation();

  // Test user listing
  testUserListing();

  // Test user retrieval
  testUserRetrieval();

  sleep(1);
}

function testHealth() {
  const res = http.get(`${BASE_URL}/health`);

  check(res, {
    'health status is 200': (r) => r.status === 200,
    'health response is valid': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.status === 'healthy';
      } catch (e) {
        return false;
      }
    },
  });

  errorRate.add(res.status !== 200);
}

function testUserCreation() {
  const payload = JSON.stringify({
    email: `user-${Date.now()}-${Math.random()}@example.com`,
    username: `user${Date.now()}${Math.floor(Math.random() * 1000)}`,
    full_name: `Test User ${Date.now()}`,
  });

  const params = {
    headers: {
      'Content-Type': 'application/json',
    },
  };

  const res = http.post(`${BASE_URL}/api/v1/users`, payload, params);

  userCreationDuration.add(res.timings.duration);

  const success = check(res, {
    'user creation status is 201': (r) => r.status === 201,
    'user creation response has id': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.id !== undefined;
      } catch (e) {
        return false;
      }
    },
  });

  errorRate.add(!success);
}

function testUserListing() {
  const res = http.get(`${BASE_URL}/api/v1/users?limit=10&offset=0`);

  const success = check(res, {
    'user listing status is 200': (r) => r.status === 200,
    'user listing response has users array': (r) => {
      try {
        const body = JSON.parse(r.body);
        return Array.isArray(body.users);
      } catch (e) {
        return false;
      }
    },
  });

  errorRate.add(!success);
}

function testUserRetrieval() {
  // This would need a real user ID
  // For now, we'll just test that the endpoint responds
  const res = http.get(`${BASE_URL}/api/v1/users/00000000-0000-0000-0000-000000000000`);

  // We expect 404 for non-existent user, which is correct behavior
  check(res, {
    'user retrieval responds': (r) => r.status === 404 || r.status === 200,
  });
}

// Setup function - runs once before all VUs start
export function setup() {
  console.log('Starting load test against:', BASE_URL);

  // Test that service is reachable
  const res = http.get(`${BASE_URL}/health`);
  if (res.status !== 200) {
    throw new Error('Service is not healthy');
  }

  console.log('Service is healthy, starting test...');
}

// Teardown function - runs once after all VUs complete
export function teardown(data) {
  console.log('Load test completed');
}
