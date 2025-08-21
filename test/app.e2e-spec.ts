import { Test, TestingModule } from '@nestjs/testing';
import { INestApplication } from '@nestjs/common';
import { App } from 'supertest/types';
import { AppModule } from './../src/app.module';
import { AuthModule } from 'src/auth/auth.module';
import { RedisModule } from 'src/redis/redis.module';
import { PrismaModule } from 'src/prisma/prisma.module';
import { NodemailerModule } from 'src/nodemailer/nodemailer.module';
import { todo } from 'node:test';

describe('AuthController (e2e)', () => {
  let app: INestApplication<App>;

  beforeEach(async () => {
    const moduleFixture: TestingModule = await Test.createTestingModule({
      imports: [
        AppModule,
        AuthModule,
        RedisModule,
        PrismaModule,
        NodemailerModule,
      ],
    }).compile();

    app = moduleFixture.createNestApplication();
    await app.init();
  });

  todo('/signUp (GET)');
  todo('/signIn (GET)');
  todo('/refresh (GET)');
  todo('/verify-email (GET)');
  todo('/google (GET)');
  todo('/google/callback (GET)');
});
