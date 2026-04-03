#!/usr/bin/env bash
# =============================================================================
#  seed.sh — Populate MI8 (news/city-scores), Erasmumu (offers), Polytech (students)
#
#  Usage:
#    ./seed.sh                          # uses defaults
#    ERASMUMU_URL=http://localhost:8085 \
#    POLYTECH_URL=http://localhost:8084 \
#    ./seed.sh
# =============================================================================
set -euo pipefail

ERASMUMU_URL="${ERASMUMU_URL:-http://localhost:8085}"
POLYTECH_URL="${POLYTECH_URL:-http://localhost:8084}"

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

ok()   { echo -e "  ${GREEN}✓${NC}  $*"; }
fail() { echo -e "  ${RED}✗${NC}  $*"; }
info() { echo -e "${YELLOW}▶${NC} $*"; }

# -----------------------------------------------------------------------------
post() {
  local url="$1"
  local body="$2"
  local label="$3"

  http_code=$(curl -s -o /tmp/seed_resp.json -w "%{http_code}" \
    -X POST "$url" \
    -H "Content-Type: application/json" \
    -d "$body")

  if [[ "$http_code" == "200" || "$http_code" == "201" ]]; then
    ok "$label  (HTTP $http_code)"
  else
    fail "$label  (HTTP $http_code) — $(cat /tmp/seed_resp.json)"
  fi
}

# =============================================================================
#  1. MI8 — news + city scores (via colporteur -> RabbitMQ -> MI8)
#  Tags must match MI8's tagImpacts keys:
#    innovation, culture, healthcare, entertainment, crisis, crime, disaster
# =============================================================================
info "Seeding MI8 news via colporteur ..."

MI8_NEWS='[
  {"id":"col-1",  "name":"Paris to Host International AI Conference",         "source":"Tech Europe",            "date":"2026-02-19", "tags":["innovation","entertainment"],    "city":"Paris",     "country":"France"},
  {"id":"col-2",  "name":"New High-Speed Rail Link Between Paris and Berlin",  "source":"European Transport News","date":"2026-02-18", "tags":["innovation"],                   "city":"Paris",     "country":"France"},
  {"id":"col-7",  "name":"Louvre Sets Record Visitor Numbers for Third Year",  "source":"Le Monde",               "date":"2026-02-17", "tags":["culture","entertainment"],      "city":"Paris",     "country":"France"},
  {"id":"col-3",  "name":"Berlin Tech Startup Raises €50M Series B",          "source":"Startup Insider",        "date":"2026-02-17", "tags":["innovation"],                   "city":"Berlin",    "country":"Germany"},
  {"id":"col-8",  "name":"Rise in Petty Crime Reported in Berlin City Centre", "source":"Der Spiegel",            "date":"2026-02-16", "tags":["crime"],                        "city":"Berlin",    "country":"Germany"},
  {"id":"col-9",  "name":"Berlin Philharmonic Opens New Cultural Season",      "source":"Tagesspiegel",           "date":"2026-02-15", "tags":["culture","entertainment"],      "city":"Berlin",    "country":"Germany"},
  {"id":"col-4",  "name":"Tokyo Unveils New Smart City Initiative",            "source":"Asia Pacific Times",     "date":"2026-02-16", "tags":["innovation"],                   "city":"Tokyo",     "country":"Japan"},
  {"id":"col-10", "name":"Japan Launches AI-Assisted Healthcare in Tokyo",     "source":"NHK World",              "date":"2026-02-15", "tags":["healthcare","innovation"],      "city":"Tokyo",     "country":"Japan"},
  {"id":"col-5",  "name":"London Named Top European Finance Hub Again",        "source":"Financial World",        "date":"2026-02-15", "tags":["innovation"],                   "city":"London",    "country":"UK"},
  {"id":"col-11", "name":"West End Theatre Season Breaks Box Office Records",  "source":"The Guardian",           "date":"2026-02-14", "tags":["culture","entertainment"],      "city":"London",    "country":"UK"},
  {"id":"col-12", "name":"London Police Report Surge in Knife Crime",          "source":"BBC News",               "date":"2026-02-13", "tags":["crime"],                        "city":"London",    "country":"UK"},
  {"id":"col-6",  "name":"Barcelona Smart Tourism Platform Launched",          "source":"Travel & Tech",          "date":"2026-02-14", "tags":["innovation","entertainment"],   "city":"Barcelona", "country":"Spain"},
  {"id":"col-13", "name":"Sonar Music Festival Announces Record-Breaking Lineup","source":"El País",              "date":"2026-02-13", "tags":["culture","entertainment"],      "city":"Barcelona", "country":"Spain"},
  {"id":"col-14", "name":"Barcelona Named Most Liveable City in Southern Europe","source":"EuroCity Index",       "date":"2026-02-12", "tags":["culture","healthcare"],         "city":"Barcelona", "country":"Spain"}
]'

if docker compose run --rm -T colporteur <<< "$MI8_NEWS"; then
  ok "MI8 news seeded"
else
  fail "MI8 seeding failed (is docker compose up?)"
fi

# =============================================================================
#  2. ERASMUMU — internship offers
# =============================================================================
info "Seeding Erasmumu offers at $ERASMUMU_URL ..."

post "$ERASMUMU_URL/offer" '{
  "title": "Backend Engineer Intern",
  "link": "https://example.com/jobs/be-intern-paris",
  "city": "Paris",
  "domain": "Software",
  "salary": 1600,
  "startDate": "2026-06-01",
  "endDate": "2026-08-31",
  "available": true
}' "Offer: Backend Engineer Intern (Paris · Software)"

post "$ERASMUMU_URL/offer" '{
  "title": "Frontend Developer Intern",
  "link": "https://example.com/jobs/fe-intern-paris",
  "city": "Paris",
  "domain": "Software",
  "salary": 1500,
  "startDate": "2026-07-01",
  "endDate": "2026-09-30",
  "available": true
}' "Offer: Frontend Developer Intern (Paris · Software)"

post "$ERASMUMU_URL/offer" '{
  "title": "Data Science Intern",
  "link": "https://example.com/jobs/ds-intern-berlin",
  "city": "Berlin",
  "domain": "Data",
  "salary": 1800,
  "startDate": "2026-06-01",
  "endDate": "2026-11-30",
  "available": true
}' "Offer: Data Science Intern (Berlin · Data)"

post "$ERASMUMU_URL/offer" '{
  "title": "Machine Learning Intern",
  "link": "https://example.com/jobs/ml-intern-berlin",
  "city": "Berlin",
  "domain": "Data",
  "salary": 2000,
  "startDate": "2026-07-01",
  "endDate": "2026-12-31",
  "available": true
}' "Offer: Machine Learning Intern (Berlin · Data)"

post "$ERASMUMU_URL/offer" '{
  "title": "Cloud Infrastructure Intern",
  "link": "https://example.com/jobs/cloud-intern-london",
  "city": "London",
  "domain": "DevOps",
  "salary": 2200,
  "startDate": "2026-05-15",
  "endDate": "2026-08-15",
  "available": true
}' "Offer: Cloud Infrastructure Intern (London · DevOps)"

post "$ERASMUMU_URL/offer" '{
  "title": "Cybersecurity Intern",
  "link": "https://example.com/jobs/sec-intern-london",
  "city": "London",
  "domain": "Security",
  "salary": 2100,
  "startDate": "2026-06-01",
  "endDate": "2026-09-01",
  "available": true
}' "Offer: Cybersecurity Intern (London · Security)"

post "$ERASMUMU_URL/offer" '{
  "title": "UX/UI Design Intern",
  "link": "https://example.com/jobs/ux-intern-barcelona",
  "city": "Barcelona",
  "domain": "Design",
  "salary": 1400,
  "startDate": "2026-06-15",
  "endDate": "2026-09-15",
  "available": true
}' "Offer: UX/UI Design Intern (Barcelona · Design)"

post "$ERASMUMU_URL/offer" '{
  "title": "Product Management Intern",
  "link": "https://example.com/jobs/pm-intern-barcelona",
  "city": "Barcelona",
  "domain": "Software",
  "salary": 1550,
  "startDate": "2026-07-01",
  "endDate": "2026-10-01",
  "available": true
}' "Offer: Product Management Intern (Barcelona · Software)"

post "$ERASMUMU_URL/offer" '{
  "title": "Embedded Systems Intern",
  "link": "https://example.com/jobs/emb-intern-tokyo",
  "city": "Tokyo",
  "domain": "Hardware",
  "salary": 1700,
  "startDate": "2026-06-01",
  "endDate": "2026-11-30",
  "available": true
}' "Offer: Embedded Systems Intern (Tokyo · Hardware)"

post "$ERASMUMU_URL/offer" '{
  "title": "Robotics Engineer Intern",
  "link": "https://example.com/jobs/rob-intern-tokyo",
  "city": "Tokyo",
  "domain": "Hardware",
  "salary": 1900,
  "startDate": "2026-08-01",
  "endDate": "2027-01-31",
  "available": true
}' "Offer: Robotics Engineer Intern (Tokyo · Hardware)"

post "$ERASMUMU_URL/offer" '{
  "title": "Blockchain Developer Intern",
  "link": "https://example.com/jobs/bc-intern-paris",
  "city": "Paris",
  "domain": "Software",
  "salary": 1750,
  "startDate": "2026-09-01",
  "endDate": "2027-02-28",
  "available": false
}' "Offer: Blockchain Developer Intern — unavailable (Paris · Software)"

# =============================================================================
#  3. POLYTECH — students
# =============================================================================
info "Seeding Polytech students at $POLYTECH_URL ..."

post "$POLYTECH_URL/student" '{
  "firstname": "Alice",
  "name": "Martin",
  "domain": "Software"
}' "Student: Alice Martin (Software)"

post "$POLYTECH_URL/student" '{
  "firstname": "Bob",
  "name": "Dupont",
  "domain": "Data"
}' "Student: Bob Dupont (Data)"

post "$POLYTECH_URL/student" '{
  "firstname": "Clara",
  "name": "Schmidt",
  "domain": "DevOps"
}' "Student: Clara Schmidt (DevOps)"

post "$POLYTECH_URL/student" '{
  "firstname": "David",
  "name": "Lopez",
  "domain": "Design"
}' "Student: David Lopez (Design)"

post "$POLYTECH_URL/student" '{
  "firstname": "Emma",
  "name": "Tanaka",
  "domain": "Hardware"
}' "Student: Emma Tanaka (Hardware)"

post "$POLYTECH_URL/student" '{
  "firstname": "Felix",
  "name": "Rossi",
  "domain": "Security"
}' "Student: Felix Rossi (Security)"

echo ""
info "All services seeded successfully."
