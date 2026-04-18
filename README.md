# EPL Hub
**English Premier League Statistics & Match Analysis Web Application**

## Project Relevance
English Premier League (EPL) is one of the most popular football leagues in the world, with millions of fans globally and a strong local audience in Kazakhstan. Football fans actively follow match results, player performance, league standings, and historical statistics. However, existing platforms are often overloaded with ads, complex interfaces, or require paid subscriptions for advanced analytics.

The goal of **EPL Hub** is to create a clean, educational, and analytics-oriented web application focused on EPL data.  
This project aligns with the *Advanced Programming* course objectives:

- Structured backend design  
- Data modeling (matches, teams, players)  
- API-based architecture  
- Concurrent request handling in Go  

The project demonstrates real-world software engineering practices such as modular architecture, REST APIs, database design, and concurrency.
 
---

## Competitor Analysis

### Existing Solutions
- **SofaScore / FlashScore** — popular but overloaded with ads and features  
- **PremierLeague.com** — official source, focused on news rather than analytics  
- **Transfermarkt** — strong statistics but complex UI  
- **Sports.kz** — local platform with limited EPL analytics  

### Competitive Advantage
EPL Hub focuses on:
- EPL only (single-league focus)
- Minimalistic and fast interface
- Educational statistics
- Free access without registration for basic features

---

## Target Audience
- Football fans interested in EPL
- IT and sports analytics students
- Amateur analysts and bloggers

**Age:** 16–35  
**Skill level:** Basic–Intermediate  
**Geography:** Kazakhstan & International

---

## Planned Features

### Core Features
- EPL teams list
- Match schedule and results
- League table (standings)
- Player statistics
- Team statistics

### Analytical Features
- Team comparison
- Match history (head-to-head)
- Player performance trends

### Technical Features
- RESTful API in Go
- Concurrent request handling
- Persistent database storage
- Modular monolithic architecture

---

## Project Scope & Limitations
- EPL only
- Monolithic architecture
- No AI predictions or betting features
- No authentication in early stages

---

## Architecture & Design

### High-Level Architecture
Client → API Handler → Service Layer → Repository → Database
![Architecture](resources/Architecture.png)

### Module Breakdown

#### API Layer
- Handles HTTP requests
- Routes endpoints
- Returns JSON

Endpoints:
- `GET /teams`
- `GET /matches`
- `GET /players/{id}`
- `GET /standings`

#### Service Layer
- Business logic
- Data aggregation
- Validation rules

#### Repository Layer
- Database interaction
- SQL queries
- Struct mapping

#### Model Layer
Entities:
- Team
- Player
- Match
- Team comparasion
- League Table Entry

---

## Use Cases
- View teams
- View matches
- View league standings
- View player statistics
- Compare teams
- Match history
- Player trends
![View_diagram](resources/view_diagram.png)

---

## Database Design (ERD)
![ERD](resources/ERD.png)

### teams
- id (PK)
- name
- stadium
- city
- coach

### players
- id (PK)
- name
- position
- team_id (FK)
- goals
- assists
- matches_played

### matches
- id (PK)
- home_team_id (FK)
- away_team_id (FK)
- home_score
- away_score
- match_date
- stadium
- round

### league_table
- id (PK)
- team_id (FK)
- wins
- losses
- draws
- goals_for
- goals_against
- points

### player_stats
- id (PK)
- player_id (FK)
- match_id (FK)
- goals
- assists
- yellow_cards
- red_cards
- minutes_played

### match_events
- id (PK)
- match_id (FK)
- event_time
- player_id (FK)
- event_type
- description

### team_stats
- id (PK)
- team_id (FK)
- season
- matches_played
- wins
- losses
- draws
- goals_for
- goals_against
- points
![UML](resources/UML.png)


---

## Design Decisions Summary
| Decision | Reason |
|--------|-------|
| Monolith | Assignment requirement |
| REST API | Simple and scalable |
| Go | Concurrency & performance |
| Layered structure | Separation of concerns |
| Relational DB | Structured sports data |
