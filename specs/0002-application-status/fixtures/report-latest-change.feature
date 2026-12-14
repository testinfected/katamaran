Feature: Report the latest change
  The status says which generation of the Application it describes, so the
  application developer knows whether it takes their latest change into
  account. The Application is reconciling until the change has rolled out.

  @wip
  Scenario: The status describes the latest change once Katamaran acted on it
    Given the application developer applied the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      | replicas |
      | web  | stateless | nginx:1.27 | 2        |
    Then the status of the Application "shop" describes its latest generation
    And the Application "shop" is ready
    And the Application "shop" is not reconciling
    And the Deployments are:
      | name | image      | replicas |
      | web  | nginx:1.27 | 2        |
