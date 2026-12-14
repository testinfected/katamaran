Feature: Report the details of components
  Each component reports facts for people to read, chosen by its type. A
  `stateless` component reports its replicas as ready over desired, and,
  when it has ports, the address of its Service inside the cluster.
  `<namespace>` stands for the namespace of the scenario.

  @wip
  Scenario: Components report their replicas, and a server its address
    When the application developer applies the Application "shop" with the components:
      | name   | type      | image      | replicas | port |
      | web    | stateless | nginx:1.27 | 2        | 80   |
      | mailer | stateless | nginx:1.27 | 1        |      |
    Then the Application "shop" is ready
    And the details of the component "web" of the Application "shop" are:
      | replicas | 2/2                               |
      | address  | web.<namespace>.svc.cluster.local |
    And the details of the component "mailer" of the Application "shop" are:
      | replicas | 1/1 |
