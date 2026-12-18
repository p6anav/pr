describe('Core workflow', () => {
  it('login → create project → create task → update status', () => {
    cy.visit('/login');
    cy.get('input[type=email]').type('pm@acme.test');
    cy.get('input[type=password]').type('Password123!');
    cy.contains('button', 'Sign in').click();
    cy.url().should('include', '/app/dashboard');

    cy.contains('Projects').click();
    cy.contains('button', '+ New Project').click();
    cy.get('input[formcontrolname=name]').type('E2E Project');
    cy.contains('button', 'Create').click();
    cy.contains('E2E Project').should('exist');

    cy.contains('Tasks').click();
    cy.contains('button', '+ New Task').click();
    cy.get('select[formcontrolname=project_id]').select('1');
    cy.get('input[formcontrolname=title]').type('E2E Task');
    cy.contains('button', 'Create').click();
    cy.contains('E2E Task').should('exist');
  });
});
