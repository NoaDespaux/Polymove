#!/bin/bash

POLYTECH="http://localhost:8084"

echo "=== Testing City Scoring System ==="
echo ""

# ── 1. Seed news with known high-impact tags ─────────────────────────────────
echo "1. Creating news with positive tags (innovation → +20 safety, +60 economy, +30 QoL, +5 culture)..."
curl -s -X POST "$POLYTECH/news" \
  -H "Content-Type: application/json" \
  -d '{
    "id":      "test-cs-1",
    "name":    "Lyon Innovation Summit",
    "source":  "Tech News",
    "date":    "2026-02-25",
    "tags":    ["innovation"],
    "city":    "Lyon",
    "country": "France"
  }' | python3 -m json.tool 2>/dev/null || echo "(raw)"
echo ""

echo "2. Creating news with culture tag (→ +15 economy, +40 QoL, +75 culture)..."
curl -s -X POST "$POLYTECH/news" \
  -H "Content-Type: application/json" \
  -d '{
    "id":      "test-cs-2",
    "name":    "Lyon Music Festival 2026",
    "source":  "Culture Today",
    "date":    "2026-02-25",
    "tags":    ["culture"],
    "city":    "Lyon",
    "country": "France"
  }' | python3 -m json.tool 2>/dev/null || echo "(raw)"
echo ""

echo "3. Creating news with crisis tag in Marseille (→ -80 safety, -100 economy, -60 QoL, -30 culture)..."
curl -s -X POST "$POLYTECH/news" \
  -H "Content-Type: application/json" \
  -d '{
    "id":      "test-cs-3",
    "name":    "Marseille Economic Crisis Deepens",
    "source":  "Finance Daily",
    "date":    "2026-02-25",
    "tags":    ["crisis"],
    "city":    "Marseille",
    "country": "France"
  }' | python3 -m json.tool 2>/dev/null || echo "(raw)"
echo ""

echo "4. Creating news with crime tag in Marseille (→ -120 safety, -50 economy, -80 QoL, -40 culture)..."
curl -s -X POST "$POLYTECH/news" \
  -H "Content-Type: application/json" \
  -d '{
    "id":      "test-cs-4",
    "name":    "Crime Rate Rises Sharply in Marseille",
    "source":  "Security Watch",
    "date":    "2026-02-25",
    "tags":    ["crime"],
    "city":    "Marseille",
    "country": "France"
  }' | python3 -m json.tool 2>/dev/null || echo "(raw)"
echo ""

# ── 2. Query individual city scores ──────────────────────────────────────────
echo "5. Get city score for Lyon (should be above base 1000 per category)..."
curl -s "$POLYTECH/city-score?city=Lyon" | python3 -m json.tool 2>/dev/null || \
curl -s "$POLYTECH/city-score?city=Lyon"
echo ""

echo "6. Get city score for Marseille (safety & economy likely dropped below 1000)..."
curl -s "$POLYTECH/city-score?city=Marseille" | python3 -m json.tool 2>/dev/null || \
curl -s "$POLYTECH/city-score?city=Marseille"
echo ""

# ── 3. Top cities ranking ─────────────────────────────────────────────────────
echo "7. Get top 5 cities by total score (Lyon should rank above Marseille)..."
curl -s "$POLYTECH/city-score/top?limit=5" | python3 -m json.tool 2>/dev/null || \
curl -s "$POLYTECH/city-score/top?limit=5"
echo ""

echo "=== Done ==="
