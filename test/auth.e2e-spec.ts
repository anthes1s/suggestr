import { INestApplication, ValidationPipe } from '@nestjs/common';
import { Test } from '@nestjs/testing';
import {
  PostgreSqlContainer,
  StartedPostgreSqlContainer,
} from '@testcontainers/postgresql';
import { RedisContainer, StartedRedisContainer } from '@testcontainers/redis';
import { AppModule } from 'src/app.module';
import { Network, StartedNetwork } from 'testcontainers';
import request from 'supertest';
import { SignUpDTO } from 'src/auth/dto/sign-up.dto';
import { execSync } from 'child_process';
import { SignInDTO } from 'src/auth/dto/sign-in.dto';

describe('AuthController (e2e)', () => {
  let app: INestApplication;
  let network: StartedNetwork;
  let pgsql: StartedPostgreSqlContainer;
  let redis: StartedRedisContainer;

  beforeAll(async () => {
    network = await new Network().start();

    pgsql = await new PostgreSqlContainer('postgres:alpine')
      .withDatabase('recommind')
      .withUsername('postgres')
      .withPassword('p455w0rd')
      .withExposedPorts(5432)
      .withNetwork(network)
      .start();

    redis = await new RedisContainer('redis:alpine')
      .withPassword('p455w0rd')
      .withExposedPorts(6379)
      .withNetwork(network)
      .start();

    process.env.DATABASE_URL = pgsql.getConnectionUri();
    process.env.REDIS_URL = redis.getConnectionUrl();

    execSync('npx prisma db push', {
      stdio: 'inherit',
      env: { ...process.env },
    });
  });

  beforeEach(async () => {
    const moduleFixture = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();

    app = moduleFixture.createNestApplication();
    app.useGlobalPipes(new ValidationPipe());
    await app.init();
  });

  afterEach(async () => {
    await app.close();
  });

  afterAll(async () => {
    await pgsql.stop();
    await redis.stop();
    await network.stop();
  });

  describe('[POST] /auth/signup', () => {
    it('should create a new user', () => {
      const URL = '/auth/signup';
      const USER_DATA: SignUpDTO = {
        name: 'test_user_123',
        email: 'test_email@recommind.com',
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(201);
    });

    it('should fail to create a new user due to same user already existing', () => {
      const URL = '/auth/signup';
      const USER_DATA: SignUpDTO = {
        name: 'test_user_123',
        email: 'test_email@recommind.com',
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(409);
    });

    it('should fail to create a new user due to undefined name', () => {
      const URL = '/auth/signup';
      const USER_DATA = {
        name: undefined,
        email: 'test_email@recommind.com',
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(400);
    });

    it('should fail to create a new user due to undefined email', () => {
      const URL = '/auth/signup';
      const USER_DATA = {
        name: 'test_user',
        email: undefined,
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(400);
    });

    it('should fail to create a new user due to undefined password', () => {
      const URL = '/auth/signup';
      const USER_DATA = {
        name: 'test_user',
        email: 'test_email@recommind.com',
        password: undefined,
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(400);
    });

    it('should fail to create a new user due to null name', () => {
      const URL = '/auth/signup';
      const USER_DATA = {
        name: null,
        email: 'test_email@recommind.com',
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(400);
    });

    it('should fail to create a new user due to null email', () => {
      const URL = '/auth/signup';
      const USER_DATA = {
        name: 'test_user',
        email: null,
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(400);
    });

    it('should fail to create a new user due to null password', () => {
      const URL = '/auth/signup';
      const USER_DATA = {
        name: 'test_user',
        email: 'test_email@recommind.com',
        password: null,
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(400);
    });

    it('should fail to create a new user due to weak password', () => {
      const URL = '/auth/signup';
      const USER_DATA = {
        name: 'test_user',
        email: 'test_email@recommind.com',
        password: 'weak',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(400);
    });
  });

  describe('[POST] /auth/signin', () => {
    it('should sign in the user', () => {
      const URL = '/auth/signin';
      const USER_DATA: SignInDTO = {
        email: 'test_email@recommind.com',
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(200);
    });

    it('should fail to sign in the user due to wrong password', () => {
      const URL = '/auth/signin';
      const USER_DATA: SignInDTO = {
        email: 'test_email@recommind.com',
        password: 'wrong-password',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(401);
    });

    it('should fail to sign in the user due to wrong email', () => {
      const URL = '/auth/signin';
      const USER_DATA: SignInDTO = {
        email: 'wrong_email@recommind.com',
        password: 'V3ry-57r0ng-p455w0rd',
      };
      return request(app.getHttpServer()).post(URL).send(USER_DATA).expect(401);
    });
  });
});
