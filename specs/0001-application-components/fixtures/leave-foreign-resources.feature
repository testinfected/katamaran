Feature: Leave foreign resources alone
  Katamaran only changes the resources it created for an Application. A
  resource with the name a component would use, but created by someone
  else, is left unchanged. Reporting the conflict is part of spec
  0002-application-status.

  @wip
  Scenario: A Deployment created by someone else is left unchanged
    Given the Deployment "web" created without Katamaran, running "nginx:1.26"
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then the Deployments are:
      | name | image      | replicas | owner |
      | web  | nginx:1.26 | 1        |       |

  @wip
  Scenario: A component of another Application is left unchanged
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    When the application developer applies the Application "blog" with the components:
      | name | type      | image      |
      | web  | stateless | ghost:5    |
    Then the Deployments are:
      | name | image      | replicas | owner            |
      | web  | nginx:1.27 | 1        | Application/shop |
