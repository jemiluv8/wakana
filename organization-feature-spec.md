# Wakana Organizations Feature Specification

## Table of Contents
1. [Overview](#overview)
2. [Database Schema](#database-schema)
3. [Models](#models)
4. [API Endpoints](#api-endpoints)
5. [Team Statistics Aggregation](#team-statistics-aggregation)
6. [UI/UX Mockups](#ui-ux-mockups)
7. [Implementation Phases](#implementation-phases)

## Overview

The initial organization work added API CRUD, invitations and acceptance. The current prototype also lets a member switch from the personal dashboard to a static organization dashboard mockup. Invitees typically join with a work account or a dedicated account.

The dashboard mockup uses sample content from the supplied reference image. It does not expose live coding activity. Project-level reporting, activity-sharing settings and reporting permissions remain future proposals. The [incremental API plan](docs/organization-api-plan.md) defines the current review order.

## Database Schema

### New Tables

```sql
-- Organizations table
CREATE TABLE organizations (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    created_by VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    settings JSONB DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT
);

CREATE INDEX idx_org_slug ON organizations(slug);
CREATE INDEX idx_org_created_by ON organizations(created_by);

-- Organization members table
CREATE TABLE organization_members (
    id BIGSERIAL PRIMARY KEY,
    organization_id VARCHAR(36) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'member',
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    invited_by VARCHAR(255),
    invitation_token VARCHAR(255) UNIQUE,
    invitation_accepted_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    permissions JSONB DEFAULT '{}',
    FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (invited_by) REFERENCES users(id) ON DELETE SET NULL,
    UNIQUE(organization_id, user_id)
);

CREATE INDEX idx_org_members_org ON organization_members(organization_id);
CREATE INDEX idx_org_members_user ON organization_members(user_id);
CREATE INDEX idx_org_members_token ON organization_members(invitation_token);

-- Organization invitations table (for pending invitations)
CREATE TABLE organization_invitations (
    id BIGSERIAL PRIMARY KEY,
    organization_id VARCHAR(36) NOT NULL,
    email VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'member',
    invited_by VARCHAR(255) NOT NULL,
    invitation_token VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,
    FOREIGN KEY (organization_id) REFERENCES organizations(id) ON DELETE CASCADE,
    FOREIGN KEY (invited_by) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX idx_org_invitations_token ON organization_invitations(invitation_token);
CREATE INDEX idx_org_invitations_email ON organization_invitations(email);
```

## Models

### Organization Model

```go
// models/organization.go
package models

import (
    "time"
    "database/sql/driver"
)

type Organization struct {
    ID          string           `json:"id" gorm:"primary_key"`
    Name        string           `json:"name" gorm:"not null;size:255"`
    Slug        string           `json:"slug" gorm:"unique;not null;size:255"`
    Description string           `json:"description,omitempty"`
    CreatedBy   string           `json:"created_by" gorm:"not null"`
    CreatedAt   CustomTime       `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
    UpdatedAt   CustomTime       `json:"updated_at" gorm:"default:CURRENT_TIMESTAMP"`
    Settings    OrganizationSettings `json:"settings" gorm:"type:jsonb;default:'{}'"`
    IsActive    bool            `json:"is_active" gorm:"default:true;type:bool"`
    
    // Relations
    Creator     *User                 `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
    Members     []OrganizationMember  `json:"members,omitempty" gorm:"foreignKey:OrganizationID"`
}

type OrganizationSettings struct {
    HeartbeatsTimeoutSec int    `json:"heartbeats_timeout_sec"`
    Timezone            string  `json:"timezone"`
    WeekStartDay        int     `json:"week_start_day"` // 0 = Sunday, 1 = Monday
    ShareLanguages      bool    `json:"share_languages"`
    ShareEditors        bool    `json:"share_editors"`
    ShareMachines       bool    `json:"share_machines"`
    ShareOSs            bool    `json:"share_oss"`
}

func (OrganizationSettings) Value() (driver.Value, error) {
    return json.Marshal(OrganizationSettings)
}

func (s *OrganizationSettings) Scan(value interface{}) error {
    bytes, ok := value.([]byte)
    if !ok {
        return errors.New("type assertion to []byte failed")
    }
    return json.Unmarshal(bytes, s)
}

type OrganizationMember struct {
    ID                    uint64        `json:"id" gorm:"primary_key"`
    OrganizationID        string        `json:"organization_id" gorm:"not null"`
    UserID                string        `json:"user_id" gorm:"not null"`
    Role                  string        `json:"role" gorm:"not null;default:'member'"`
    JoinedAt             CustomTime     `json:"joined_at" gorm:"default:CURRENT_TIMESTAMP"`
    InvitedBy            string         `json:"invited_by,omitempty"`
    InvitationToken      string         `json:"-" gorm:"unique"`
    InvitationAcceptedAt *CustomTime    `json:"invitation_accepted_at,omitempty"`
    IsActive             bool           `json:"is_active" gorm:"default:true;type:bool"`
    Permissions          MemberPermissions `json:"permissions" gorm:"type:jsonb;default:'{}'"`
    
    // Relations
    Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
    User        *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
    Inviter     *User         `json:"inviter,omitempty" gorm:"foreignKey:InvitedBy"`
}

type MemberPermissions struct {
    ViewStats       bool `json:"view_stats"`
    InviteMembers   bool `json:"invite_members"`
    ManageSettings  bool `json:"manage_settings"`
    ViewAllMembers  bool `json:"view_all_members"`
}

type OrganizationInvitation struct {
    ID              uint64      `json:"id" gorm:"primary_key"`
    OrganizationID  string      `json:"organization_id" gorm:"not null"`
    Email           string      `json:"email" gorm:"not null;size:255"`
    Role            string      `json:"role" gorm:"not null;default:'member'"`
    InvitedBy       string      `json:"invited_by" gorm:"not null"`
    InvitationToken string      `json:"-" gorm:"unique;not null"`
    CreatedAt       CustomTime  `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
    ExpiresAt       CustomTime  `json:"expires_at" gorm:"not null"`
    AcceptedAt      *CustomTime `json:"accepted_at,omitempty"`
    
    // Relations
    Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
    Inviter      *User        `json:"inviter,omitempty" gorm:"foreignKey:InvitedBy"`
}

// Role constants
const (
    OrgRoleOwner  = "owner"
    OrgRoleAdmin  = "admin"
    OrgRoleMember = "member"
    OrgRoleViewer = "viewer"
)

// Permission helpers
func (m *OrganizationMember) CanViewStats() bool {
    return m.Role == OrgRoleOwner || m.Role == OrgRoleAdmin || m.Permissions.ViewStats
}

func (m *OrganizationMember) CanInviteMembers() bool {
    return m.Role == OrgRoleOwner || m.Role == OrgRoleAdmin || m.Permissions.InviteMembers
}

func (m *OrganizationMember) CanManageSettings() bool {
    return m.Role == OrgRoleOwner || m.Role == OrgRoleAdmin || m.Permissions.ManageSettings
}

func (m *OrganizationMember) IsOwnerOrAdmin() bool {
    return m.Role == OrgRoleOwner || m.Role == OrgRoleAdmin
}
```

## API Endpoints

### Organization Management

```go
// internal/api/organization.go
package api

// Implemented CRUD, documented in docs/organization-api-plan.md
// POST /api/v1/organizations
// GET /api/v1/organizations
// GET /api/v1/organizations/{slug}
// PUT /api/v1/organizations/{slug}
// DELETE /api/v1/organizations/{slug}

// Future endpoints
// Member Management
// GET /api/organizations/:slug/members
// POST /api/organizations/:slug/members/invite
type InviteMemberRequest struct {
    Email       string            `json:"email" binding:"required,email"`
    Role        string            `json:"role" binding:"required,oneof=admin member viewer"`
    Permissions MemberPermissions `json:"permissions"`
}

// PUT /api/organizations/:slug/members/:userId
type UpdateMemberRequest struct {
    Role        string            `json:"role" binding:"oneof=admin member viewer"`
    Permissions MemberPermissions `json:"permissions"`
}

// DELETE /api/organizations/:slug/members/:userId

// Future work — organization statistics
// GET /api/v1/organizations/{slug}/stats
// GET /api/organizations/:slug/stats/summary
// GET /api/organizations/:slug/stats/contributors
```

### Repository Interface

```go
// repositories/organization.go
package repositories

type IOrganizationRepository interface {
    // Organization CRUD
    CreateOrganization(org *models.Organization) error
    GetOrganizationBySlug(slug string) (*models.Organization, error)
    GetOrganizationsByUser(userID string) ([]*models.Organization, error)
    UpdateOrganization(org *models.Organization) error
    DeleteOrganization(orgID string) error
    
    // Member management
    AddMember(member *models.OrganizationMember) error
    GetMemberByUserAndOrg(userID, orgID string) (*models.OrganizationMember, error)
    GetMembersByOrganization(orgID string) ([]*models.OrganizationMember, error)
    UpdateMember(member *models.OrganizationMember) error
    RemoveMember(orgID, userID string) error
    
    // Invitations
    CreateInvitation(invitation *models.OrganizationInvitation) error
    GetInvitationByToken(token string) (*models.OrganizationInvitation, error)
    AcceptInvitation(token string, userID string) error
    GetPendingInvitations(orgID string) ([]*models.OrganizationInvitation, error)
}
```

## Team Statistics Aggregation

Deferred beyond the first iteration. The proposed approach uses the account that accepted the invitation. Before enabling reports, explain that personal work recorded under that account could also count.

### Approach 1: Real-time Aggregation

```go
// services/organization_stats.go
package services

type OrganizationStatsService struct {
    heartbeatRepo repositories.IHeartbeatRepository
    summaryRepo   repositories.ISummaryRepository
    orgRepo       repositories.IOrganizationRepository
}

func (s *OrganizationStatsService) GetOrganizationStats(orgID string, from, to time.Time) (*OrganizationStats, error) {
    // Load the organization
    org, err := s.orgRepo.GetOrganizationBySlug(orgID)
    if err != nil {
        return nil, err
    }
    
    // Get all members
    members, err := s.orgRepo.GetMembersByOrganization(org.ID)
    if err != nil {
        return nil, err
    }
    
    // Aggregate stats for each member
    stats := &OrganizationStats{
        Organization: org,
        Period:       Period{From: from, To: to},
        TotalTime:    0,
        Contributors: make([]*ContributorStats, 0),
    }
    
    for _, member := range members {
        if !member.IsActive {
            continue
        }
        
        heartbeats, err := s.heartbeatRepo.GetAllWithin(from, to, &models.User{ID: member.UserID})
        if err != nil {
            return nil, err
        }
        
        // Calculate member contribution
        contribution := s.calculateContribution(heartbeats)
        stats.Contributors = append(stats.Contributors, contribution)
        stats.TotalTime += contribution.TotalTime
    }
    
    return stats, nil
}

type OrganizationStats struct {
    Organization *models.Organization    `json:"organization"`
    Period       Period                  `json:"period"`
    TotalTime    time.Duration          `json:"total_time"`
    Contributors []*ContributorStats    `json:"contributors"`
    Languages    []*LanguageStats       `json:"languages"`
    DailyStats   []*DailyStats         `json:"daily_stats"`
}

type ContributorStats struct {
    User        *models.User           `json:"user"`
    TotalTime   time.Duration         `json:"total_time"`
    DailyAverage time.Duration        `json:"daily_average"`
    Languages   map[string]time.Duration `json:"languages"`
}
```

### Approach 2: Pre-computed Summaries

```go
// models/organization_summary.go
package models

// Pre-computed organization summaries table
type OrganizationSummary struct {
    ID               uint64     `json:"id" gorm:"primary_key"`
    OrganizationID   string     `json:"organization_id" gorm:"not null;index:idx_org_summary"`
    Date             time.Time  `json:"date" gorm:"not null;index:idx_org_summary"`
    TotalSeconds     int64      `json:"total_seconds"`
    UniqueContributors int      `json:"unique_contributors"`
    LanguageStats    JSONB      `json:"language_stats" gorm:"type:jsonb"`
    ContributorStats JSONB      `json:"contributor_stats" gorm:"type:jsonb"`
    CreatedAt        CustomTime `json:"created_at" gorm:"default:CURRENT_TIMESTAMP"`
    
    // Relations
    Organization *Organization `json:"organization,omitempty" gorm:"foreignKey:OrganizationID"`
}

// Background worker to compute daily summaries
func (w *OrganizationSummaryWorker) ComputeDailySummaries() {
    // Run daily at midnight
    organizations := w.orgRepo.GetActiveOrganizations()
    
    for _, org := range organizations {
        summary := w.computeOrganizationSummary(org, time.Now().AddDate(0, 0, -1))
        w.summaryRepo.SaveOrganizationSummary(summary)
    }
}
```

### Approach 3: Hybrid with Caching

```go
// services/organization_cache.go
package services

type OrganizationStatsCache struct {
    redis    *redis.Client
    statsService *OrganizationStatsService
}

func (c *OrganizationStatsCache) GetStats(orgID string, from, to time.Time) (*OrganizationStats, error) {
    // Check cache first
    cacheKey := fmt.Sprintf("org:stats:%s:%d:%d", orgID, from.Unix(), to.Unix())
    
    cached, err := c.redis.Get(cacheKey).Result()
    if err == nil {
        var stats OrganizationStats
        json.Unmarshal([]byte(cached), &stats)
        return &stats, nil
    }
    
    // Compute if not cached
    stats, err := c.statsService.GetOrganizationStats(orgID, from, to)
    if err != nil {
        return nil, err
    }
    
    // Cache for appropriate duration based on time range
    ttl := c.calculateTTL(from, to)
    data, _ := json.Marshal(stats)
    c.redis.Set(cacheKey, data, ttl)
    
    return stats, nil
}

func (c *OrganizationStatsCache) calculateTTL(from, to time.Time) time.Duration {
    duration := to.Sub(from)
    
    switch {
    case duration <= 24*time.Hour:
        return 15 * time.Minute // Today's data changes frequently
    case duration <= 7*24*time.Hour:
        return 1 * time.Hour // Week data moderately stable
    default:
        return 6 * time.Hour // Longer periods very stable
    }
}
```

## UI/UX Mockups

### Organization Dashboard (Low-Fi)

```
┌─────────────────────────────────────────────────────────────────┐
│ 🏢 Organization: Acme Corp                         [⚙️ Settings] │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│ 📊 Team Overview                            Period: [This Week ▼]│
│ ┌─────────────────────────────────────────────────────────────┐│
│ │                                                               ││
│ │ Total Time: 156 hrs 42 mins                                  ││
│ │                                                               ││
│ │ Active Contributors: 8/12                                     ││
│ │                                                               ││
│ │                                                               ││
│ └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│ 📈 Activity Timeline                                            │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │     ^                                                        ││
│ │  8h │    ╭─╮       ╭─────╮                                 ││
│ │  6h │ ╭──╯ ╰──╮ ╭──╯     ╰──╮      ╭───╮                  ││
│ │  4h │╭╯       ╰─╯           ╰──╮ ╭─╯   ╰─╮                ││
│ │  2h ├─────────────────────────────────────┤                ││
│ │     │ Mon  Tue  Wed  Thu  Fri  Sat  Sun  │                ││
│ └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│ 👥 Top Contributors                                             │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │ 1. Alice Johnson    ████████████████████ 42h 15m           ││
│ │ 2. Bob Smith        ████████████████ 38h 30m               ││
│ │ 3. Charlie Davis    ████████████ 28h 45m                   ││
│ │ 4. Diana Miller     ████████ 22h 10m                       ││
│ │                                         [View All →]        ││
│ └─────────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────┘
```

### Organization Settings Page

```
┌─────────────────────────────────────────────────────────────────┐
│ ← Back to Dashboard          Organization Settings              │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│ 📝 General Settings                                             │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │ Organization Name: [Acme Corp                            ]  ││
│ │ URL Slug:         [acme-corp                            ]  ││
│ │ Description:      [Building awesome products together    ]  ││
│ │                  [                                      ]  ││
│ │ Timezone:         [America/New_York               ▼]       ││
│ │                                          [Save Changes]     ││
│ └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│ 👥 Members (12)                                  [+ Invite New] │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │ Name              Email                Role      Actions    ││
│ │ ─────────────────────────────────────────────────────────  ││
│ │ Alice Johnson     alice@acme.com       Owner     [···]     ││
│ │ Bob Smith         bob@acme.com         Admin     [···]     ││
│ │ Charlie Davis     charlie@acme.com     Member    [···]     ││
│ │ Diana Miller      diana@acme.com       Member    [···]     ││
│ │                                                  [Load More]││
│ └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│ 🔒 Privacy Settings                                             │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │ ☑ Share language statistics within organization            ││
│ │ ☑ Share editor statistics within organization              ││
│ │ ☐ Share machine statistics within organization             ││
│ │ ☐ Make organization profile public                         ││
│ └─────────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────┘
```

### Member Invitation Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    Invite Team Members                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│ 📧 Email Addresses (one per line)                               │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │ john.doe@example.com                                        ││
│ │ jane.smith@example.com                                      ││
│ │ mike.wilson@example.com                                     ││
│ │                                                             ││
│ └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│ 👤 Default Role: [Member                                    ▼] │
│                                                                 │
│ 🔑 Permissions:                                                 │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │ ☑ View team statistics                                     ││
│ │ ☐ Invite new members                                       ││
│ │ ☐ Manage organization settings                             ││
│ └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│ 💬 Personal Message (optional)                                  │
│ ┌─────────────────────────────────────────────────────────────┐│
│ │ Hey! Join our team on Wakana to track our coding time      ││
│ │ together. Looking forward to collaborating!                 ││
│ └─────────────────────────────────────────────────────────────┘│
│                                                                 │
│                              [Cancel] [Send Invitations →]      │
└─────────────────────────────────────────────────────────────────┘
```

### Mobile-Responsive Team View

```
┌─────────────────────┐
│ 🏢 Acme Corp       │
│ ☰ Menu             │
├─────────────────────┤
│ Week: 156h 42m     │
│ Contributors: 8/12  │
├─────────────────────┤
│ 📊 Quick Stats      │
│ ┌───────────────────┤
│ │ Today: 22h 15m   │
│ │ ▓▓▓▓▓▓▓▓▓▓ 75%  │
│ │                  │
│ │ This Week:       │
│ │ M T W T F S S    │
│ │ ▅ █ ▇ █ ▆ ▂ ▁    │
│ └───────────────────┤
│                     │
│ 👥 Top Today        │
│ ┌───────────────────┤
│ │ Alice J. - 8h 20m│
│ │ Bob S.   - 6h 15m│
│ │ Charlie  - 4h 30m│
│ │ [See All →]      │
│ └───────────────────┤
└─────────────────────┘
```

## Implementation Phases

### First iteration

1. Create, list, retrieve, update and delete organizations with owner membership.
2. Issue, list and revoke invitations.
3. Accept invitations and list members.
4. Leave an organization or remove a member.
5. Transfer ownership and review archiving and account deletion.

Include authorization and tests in each increment. Review each change separately.

### Future work

Revisit reporting and frontend integration separately after API review.

## Security Considerations

1. **Authorization**: Implement proper role-based access control
2. **Data Isolation**: Ensure organization data is properly isolated
3. **Invitation Security**: Use secure tokens with expiration
4. **Rate Limiting**: Implement rate limits on invitation endpoints
5. **Audit Logging**: Log all organization-related actions

## Performance Considerations

Index membership lookups and paginate member lists.

## Migration Strategy

Add organization and membership tables first. Add invitations when that increment begins. Leave existing activity tables and personal APIs unchanged.
