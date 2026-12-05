# Support Policy

## Overview

ObservabilityEngine provides multiple tiers of support to meet the needs of different users, from individual developers to enterprise organizations. This document outlines our support offerings, response times, and how to get help.

---

## Support Channels

### Community Support (Free)

**GitHub Issues & Discussions**
- **URL**: https://github.com/observabilityengine/observabilityengine/issues
- **Best for**: Bug reports, feature requests, general questions
- **Response time**: Best effort, typically 2-5 business days
- **Available**: Public community support

**Discussion Forum**
- **URL**: https://github.com/observabilityengine/observabilityengine/discussions
- **Best for**: General questions, usage help, sharing experiences
- **Response time**: Best effort, community-driven
- **Available**: Open to all

**Stack Overflow**
- **Tag**: `observabilityengine`
- **Best for**: Technical questions and troubleshooting
- **Response time**: Community-driven
- **Tip**: Use clear examples and error messages

### Enterprise Support (Paid)

Contact: contact@navinbruas.com

---

## Support Tiers

### Tier 1: Community (Free)

Ideal for: Individual developers, hobbyists, evaluation

**Included**:
- GitHub Issues support (best effort)
- Community forum access
- Public documentation and guides
- Community contributions and fixes
- Self-service troubleshooting

**Response Times**: Best effort, no SLA
- **Bug Reports**: 2-5 business days
- **Feature Requests**: 5-10 business days
- **Questions**: Depends on community availability

**Escalation**: None

**Who**: Anyone can use; community-driven response

---

### Tier 2: Professional (Contact for pricing)

Ideal for: Teams, startups, small-medium businesses using ObservabilityEngine in production

**Included**:
- Everything in Community tier
- Priority GitHub issue handling
- Email support (contact@navinbruas.com)
- 1 private Slack channel for team
- Early access to new releases
- Architecture reviews (quarterly)
- Custom deployment guidance

**Response Times** (business hours, EST/UTC-5):
- **Critical Issues**: 4 hours initial response, 8 hours resolution target
- **High Priority**: 8 hours initial response, 24 hours resolution target
- **Medium Priority**: 24 hours initial response, 5 days resolution target
- **Low Priority**: 48 hours initial response, 15 days resolution target

**Escalation**: Yes, to product engineering team
**Availability**: Monday-Friday, 9 AM - 6 PM EST
**SLA**: 99.5% response time adherence

---

### Tier 3: Enterprise (Contact for pricing)

Ideal for: Large organizations, mission-critical deployments

**Included**:
- Everything in Professional tier
- 24/7/365 support with dedicated support engineer
- Private Slack channel + phone support
- Monthly business review and strategy planning
- Quarterly architecture reviews and optimization
- Custom feature development consultations
- Priority bug fix queue
- Security incident response support
- Pre-release version access and beta testing
- On-site support available (additional fee)

**Response Times**:
- **Critical Issues**: 1 hour initial response, 4 hours resolution target
- **High Priority**: 2 hours initial response, 8 hours resolution target
- **Medium Priority**: 4 hours initial response, 24 hours resolution target
- **Low Priority**: 8 hours initial response, 5 days resolution target

**Escalation**: Immediate to product engineering leadership
**Availability**: 24/7/365, including weekends and holidays
**SLA**: 99.9% response time adherence, with financial penalties for non-compliance

---

## Severity Levels

### Critical (P0)
- **Definition**: Production system down, data loss risk, security vulnerability, compliance violation
- **Examples**:
  - Core service completely unavailable
  - Data corruption or loss
  - Security breach or vulnerability exploit
  - Compliance violation affecting operations
- **Action**: Immediate investigation and emergency response

### High (P1)
- **Definition**: Major functionality impaired, workaround not available, significant performance impact
- **Examples**:
  - Metrics collection not working
  - Trace pipeline processing failures
  - Metrics accuracy issues
  - Significant performance degradation (>50%)
- **Action**: Priority investigation with frequent updates

### Medium (P2)
- **Definition**: Feature not working as expected, workaround available, moderate performance impact
- **Examples**:
  - Specific query type failing
  - Dashboard rendering issues
  - Minor performance degradation
  - Configuration options not working
- **Action**: Standard investigation and fix

### Low (P3)
- **Definition**: Minor issue, cosmetic problem, feature request, edge case
- **Examples**:
  - Documentation typos
  - UI inconsistencies
  - Feature enhancements
  - Behavioral edge cases
- **Action**: Backlog for next release cycle

---

## Getting Support

### For Community Support

1. **Check documentation**: https://docs.observabilityengine.dev
2. **Search existing issues**: https://github.com/observabilityengine/observabilityengine/issues
3. **Create a new issue**: Include:
   - ObservabilityEngine version
   - Go version
   - Operating system
   - Detailed reproduction steps
   - Error messages and logs
   - Configuration (sanitized)

### For Professional/Enterprise Support

1. **Email**: contact@navinbruas.com (include your support tier)
2. **Include**:
   - Support ticket number (if existing)
   - Severity level assessment
   - Affected modules and components
   - Environment details (dev/staging/production)
   - Reproduction steps
   - Error messages and logs
   - Business impact statement

3. **SLA Clock**:
   - Starts: When support team receives complete issue report
   - Stops: When resolution is delivered
   - Paused: When awaiting customer response (up to 24 hours)

---

## Documentation & Self-Service

### Documentation
- **Main Docs**: https://docs.observabilityengine.dev
- **API Reference**: https://pkg.go.dev/github.com/observabilityengine/observabilityengine
- **Guides**: Available in `/docs` directory of repository
- **Examples**: See `/examples` directory

### Troubleshooting Resources
- **Common Issues**: https://docs.observabilityengine.dev/troubleshooting
- **Performance Tuning**: https://docs.observabilityengine.dev/performance
- **Security Guide**: See SECURITY.md in repository
- **FAQ**: https://docs.observabilityengine.dev/faq

### Getting More Help
- **Video Tutorials**: https://www.youtube.com/observabilityengine
- **Webinars**: Quarterly webinars on new features and best practices
- **Community Chat**: Slack workspace (join via https://slack.observabilityengine.dev)

---

## Support Process

### Issue Creation

```
Issue Template:
- Title: [MODULE] Brief description
- Severity: Critical/High/Medium/Low
- Version: X.Y.Z
- Environment: dev/staging/production
- Reproduction: Step-by-step instructions
- Expected: What should happen
- Actual: What actually happens
- Logs: Relevant error messages
- Config: Sanitized configuration (remove secrets)
```

### Resolution Process

1. **Acknowledgment** (within SLA)
   - Support team confirms receipt
   - Initial assessment of severity
   - Assignment to appropriate team

2. **Investigation** (within SLA)
   - Reproducibility assessment
   - Root cause analysis
   - Workaround identification (if available)

3. **Communication**
   - Regular updates (at least every 24 hours for P1/P2)
   - Status changes communicated immediately
   - Escalations announced

4. **Resolution**
   - Fix delivered or workaround provided
   - Documentation updated if needed
   - Customer verification of fix

5. **Closure**
   - Customer confirmation of resolution
   - Issue documentation for knowledge base
   - Follow-up check (24 hours later)

---

## Upgrade & Maintenance Support

### Release Support
- **Latest Release**: Full support
- **Previous Release**: 6 months of support
- **Older Releases**: Security patches only, for 12 months total

### Upgrade Path Support
- **Community**: Self-service, best effort support in issues
- **Professional**: Guided upgrade assistance (1-2 sessions)
- **Enterprise**: Dedicated upgrade support with testing

### Scheduled Maintenance
- **Notification**: 14 days advance notice for planned maintenance
- **Windows**: Preferably during agreed maintenance windows
- **Duration**: Typically < 1 hour
- **Enterprise**: Custom maintenance windows negotiated

---

## Training & Professional Services

### Available Services

**Consulting**
- Architecture design review (1-2 days)
- Performance optimization (2-5 days)
- Custom module development (flexible)
- Migration assistance (flexible)

**Training**
- On-site training (available)
- Virtual instructor-led courses (scheduled)
- Self-paced online training (available now)
- Internal training customization

**Implementation Support**
- Deployment planning
- Infrastructure setup
- Performance tuning
- Monitoring setup and validation

Contact: contact@navinbruas.com

---

## Service Level Agreements (SLAs)

### Enterprise SLA Terms

**Uptime SLA**: 99.9% availability for monitored services
**Response SLA**: See severity levels above
**Resolution Target**: See severity levels above
**Monthly Review**: Yes
**Credits**: For non-compliance (see enterprise agreement)

### SLA Exclusions
- Issues not reproducible in ObservabilityEngine
- Customer misconfiguration
- Customer infrastructure failures
- Third-party service failures
- Force majeure events
- Customer refusal to provide diagnostics

---

## Support Lifecycle

| Aspect | Timeline |
|--------|----------|
| **Free Trial** | Unlimited |
| **Version Support** | 18 months from release |
| **Security Patches** | 24 months from release |
| **Sunset Notice** | 6 months advance notice |
| **Community Support** | Indefinite (best effort) |

---

## Feedback & Feature Requests

**How to Request Features**:
1. Check [existing requests](https://github.com/observabilityengine/observabilityengine/issues?q=label%3Aenhancement)
2. Create [new feature request](https://github.com/observabilityengine/observabilityengine/issues/new?template=feature_request.md)
3. Vote on features you want with 👍
4. Enterprise: Request direct to support team (higher priority)

**Feature Request Evaluation**:
- User demand (votes and comments)
- Strategic alignment
- Implementation complexity
- Community contribution potential
- Timeline: Response within 2 weeks

---

## Escalation Path

### Community Support
1. Reopen closed issue with additional info
2. Post in discussions
3. Tag relevant maintainers

### Professional Support
1. Request escalation in support ticket
2. Request call with support engineer
3. Escalation to product manager (if needed)

### Enterprise Support
1. Escalate in support ticket (automatic to engineering)
2. Conference call with team
3. Executive escalation if needed

---

## Contact Information

| Channel | Contact | Best For |
|---------|---------|----------|
| **GitHub Issues** | https://github.com/observabilityengine/observabilityengine/issues | Bugs, features (free) |
| **Email** | contact@navinbruas.com | Support tiers |
| **Security** | contact@navinbruas.com | Vulnerabilities |
| **Enterprise** | contact@navinbruas.com | Pricing, services |
| **General** | contact@navinbruas.com | General inquiries |

---

## Support Team Availability

- **Community Support**: 24/7 via GitHub (best effort)
- **Professional Support**: Mon-Fri 9 AM-6 PM EST
- **Enterprise Support**: 24/7/365

---

**Version**: 1.0  
**Last Updated**: January 5, 2026  
**Next Review**: July 5, 2026
