Feature: Reject invalid Applications
  A mistake in an Application is rejected when it is applied, with a message
  that names the mistake, and nothing is created.

  @wip
  Scenario Outline: An invalid component is rejected
    When the application developer applies the Application:
      """yaml
      apiVersion: katamaran.io/v1alpha1
      kind: Application
      metadata:
        name: shop
      spec:
        components:
          - name: <name>
            type: <type>
            properties:
              <properties>
      """
    Then the Application is rejected with a message containing "<message>"
    And there are no Deployments

    Examples:
      | case                | name | type      | properties                                  | message          |
      | unknown type        | web  | webserver | { image: nginx:1.27 }                       | type             |
      | missing image       | web  | stateless | { replicas: 2 }                             | image            |
      | negative replicas   | web  | stateless | { image: nginx:1.27, replicas: -1 }         | replicas         |
      | port out of range   | web  | stateless | { image: nginx:1.27, ports: [{port: 0}] }   | port             |
      | unknown property    | web  | stateless | { image: nginx:1.27, replica: 2 }           | replica          |
      | invalid name        | Web  | stateless | { image: nginx:1.27 }                       | name             |
      | unnamed ports       | web  | stateless | { image: nginx:1.27, ports: [{port: 80}, {port: 443}] } | named |

  @wip
  Scenario: Two components with the same name are rejected
    When the application developer applies the Application "shop" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
      | web  | stateless | nginx:1.28 |
    Then the Application is rejected with a message containing "web"
    And there are no Deployments

  @wip
  Scenario: An Application name longer than a label value is rejected
    When the application developer applies the Application "a-name-that-is-much-longer-than-sixty-three-characters-the-label-limit" with the components:
      | name | type      | image      |
      | web  | stateless | nginx:1.27 |
    Then the Application is rejected with a message containing "63"
    And there are no Deployments
