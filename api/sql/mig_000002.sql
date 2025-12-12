INSERT INTO
    todo (id, title, content, created_at, updated_at)
VALUES
    (
        uuid_generate_v4 (),
        'Buy groceries',
        'Milk, eggs, bread, and coffee',
        NOW (),
        NOW ()
    ),
    (
        uuid_generate_v4 (),
        'Read book',
        'Finish reading "The Pragmatic Programmer"',
        NOW (),
        NOW ()
    ),
    (
        uuid_generate_v4 (),
        'Workout',
        'Leg day at the gym for 1 hour',
        NOW (),
        NOW ()
    ),
    (
        uuid_generate_v4 (),
        'Call Mom',
        'Check in and see how she is doing',
        NOW (),
        NOW ()
    ),
    (
        uuid_generate_v4 (),
        'Project task',
        'Implement pagination for the API',
        NOW (),
        NOW ()
    );