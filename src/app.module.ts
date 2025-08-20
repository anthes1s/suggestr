import { Module } from '@nestjs/common';
import { AuthModule } from './auth/auth.module';
import { PrismaModule } from './prisma/prisma.module';
import { NodemailerModule } from './nodemailer/nodemailer.module';
import { ConfigModule } from '@nestjs/config';
import { RedisModule } from './redis/redis.module';

@Module({
  imports: [ConfigModule.forRoot(), AuthModule, PrismaModule, NodemailerModule, RedisModule],
})
export class AppModule {}
