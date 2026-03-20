#!/bin/bash

echo "=== Testing Inter-Service Communication: Internship Registration ==="
echo ""

# Step 1: Create a student in Polytech
echo "1. Creating student (Leo Bronsin, DevOps)..."
STUDENT_RESPONSE=$(curl -s -X POST http://localhost:8084/student \
  -H "Content-Type: application/json" \
  -d '{
    "firstname": "Leo",
    "name": "Bronsin",
    "domain": "DevOps"
  }')
echo "$STUDENT_RESPONSE"
STUDENT_ID=$(echo "$STUDENT_RESPONSE" | grep -o '"id":[0-9]*' | grep -o '[0-9]*')
echo "Student ID: $STUDENT_ID"
echo ""

# Step 2: Create an offer in Erasmumu (DevOps - matching domain)
echo "2. Creating offer in Erasmumu (DevOps domain - should match)..."
OFFER_RESPONSE=$(curl -s -X POST http://localhost:8085/offer \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Enhance CI/CD pipelines for dev teams",
    "link": "https://example.com/devops-internship",
    "city": "Paris",
    "domain": "DevOps",
    "salary": 1500,
    "startDate": "2026-06-01",
    "endDate": "2026-08-31",
    "available": true
  }')
echo "$OFFER_RESPONSE"
OFFER_ID=$(echo "$OFFER_RESPONSE" | grep -o '"id":"[^"]*"' | sed 's/"id":"\([^"]*\)"/\1/')
echo "Offer ID: $OFFER_ID"
echo ""

# Step 3: Register internship (should be approved - domains match)
echo "3. Registering internship (domains match - should be Approved)..."
INTERNSHIP_RESPONSE=$(curl -s -X POST http://localhost:8084/internship \
  -H "Content-Type: application/json" \
  -d "{
    \"studentId\": $STUDENT_ID,
    \"offerId\": \"$OFFER_ID\"
  }")
echo "$INTERNSHIP_RESPONSE"
INTERNSHIP_ID=$(echo "$INTERNSHIP_RESPONSE" | grep -o '"id":[0-9]*' | grep -o '[0-9]*')
echo ""

# Step 4: Retrieve internship status
echo "4. Retrieving internship status by ID ($INTERNSHIP_ID)..."
curl -s http://localhost:8084/internship/$INTERNSHIP_ID | json_pp || \
curl -s http://localhost:8084/internship/$INTERNSHIP_ID
echo ""
echo ""

# Step 5: Create another offer with different domain (IT)
echo "5. Creating another offer (IT domain - different from student)..."
OFFER2_RESPONSE=$(curl -s -X POST http://localhost:8085/offer \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Software Engineer Intern",
    "link": "https://example.com/it-internship",
    "city": "Lyon",
    "domain": "IT",
    "salary": 1800,
    "startDate": "2026-07-01",
    "endDate": "2026-09-30",
    "available": true
  }')
echo "$OFFER2_RESPONSE"
OFFER2_ID=$(echo "$OFFER2_RESPONSE" | grep -o '"id":"[^"]*"' | sed 's/"id":"\([^"]*\)"/\1/')
echo "Offer ID: $OFFER2_ID"
echo ""

# Step 6: Try to register with mismatched domain (should be rejected)
echo "6. Registering internship (domains DON'T match - should be Rejected)..."
INTERNSHIP2_RESPONSE=$(curl -s -X POST http://localhost:8084/internship \
  -H "Content-Type: application/json" \
  -d "{
    \"studentId\": $STUDENT_ID,
    \"offerId\": \"$OFFER2_ID\"
  }")
echo "$INTERNSHIP2_RESPONSE"
INTERNSHIP2_ID=$(echo "$INTERNSHIP2_RESPONSE" | grep -o '"id":[0-9]*' | grep -o '[0-9]*')
echo ""

# Step 7: Retrieve rejected internship status
echo "7. Retrieving rejected internship status by ID ($INTERNSHIP2_ID)..."
curl -s http://localhost:8084/internship/$INTERNSHIP2_ID | json_pp || \
curl -s http://localhost:8084/internship/$INTERNSHIP2_ID
echo ""
echo ""

echo "=== Test Complete ==="
